// Package resilience protege a API de picos de acesso (versão Fiber): sem isto cada
// visita vai até o Postgres, as requisições se acumulam esperando conexão do pool e
// o processo trava.
//
//   - Config: timeouts do servidor (cliente lento não prende conexão para sempre).
//   - LoadShed: teto de requisições em andamento; acima dele, 503 rápido em vez de
//     fila infinita.
//   - Cache: GETs públicos (iguais para todo visitante) ficam em memória por alguns
//     segundos; N pedidos iguais ao mesmo tempo fazem UMA consulta.
//   - Healthcheck: subcomando usado pelo healthcheck do Docker.
//
// Configuração por ambiente: MAX_INFLIGHT_REQUESTS (200), PUBLIC_CACHE_TTL_SECONDS
// (30). Zero desliga o respectivo recurso.
package resilience

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/sync/singleflight"
)

// EnvInt lê um inteiro >= 0 do ambiente, ou devolve def.
func EnvInt(name string, def int) int {
	if v, err := strconv.Atoi(strings.TrimSpace(os.Getenv(name))); err == nil && v >= 0 {
		return v
	}
	return def
}

// Config devolve a configuração do Fiber com timeouts. Sem eles o fasthttp espera
// para sempre por cliente lento ou conexão parada.
func Config() fiber.Config {
	return fiber.Config{
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  2 * time.Minute,
	}
}

// Healthcheck faz GET em url e devolve o código de saída do processo: 0 se 200.
func Healthcheck(url string) int {
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 1
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}

// Health responde 200 sem tocar no banco: diz que o processo atende.
func Health(c *fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.SendString("ok")
}

// ── Teto de requisições em andamento ────────────────────────────────────────────

// LoadShed deixa no máximo max requisições em andamento. Quem chega com o teto cheio
// espera até wait por uma vaga; sem vaga, recebe 503 com Retry-After. exempt (pode
// ser nil) diz o que passa sempre (health). Preflight do CORS também passa.
func LoadShed(max int, wait time.Duration, exempt func(*fiber.Ctx) bool) fiber.Handler {
	if max <= 0 {
		return func(c *fiber.Ctx) error { return c.Next() }
	}
	slots := make(chan struct{}, max)
	return func(c *fiber.Ctx) error {
		if c.Method() == fiber.MethodOptions || (exempt != nil && exempt(c)) {
			return c.Next()
		}
		select {
		case slots <- struct{}{}:
		default:
			t := time.NewTimer(wait)
			select {
			case slots <- struct{}{}:
				t.Stop()
			case <-t.C:
				return shed(c)
			}
		}
		defer func() { <-slots }()
		return c.Next()
	}
}

var shedCount atomic.Int64

func shed(c *fiber.Ctx) error {
	// Um log a cada 100 para não inundar a saída no meio do pico.
	if n := shedCount.Add(1); n%100 == 1 {
		log.Printf("sobrecarga: requisições recusadas com 503 (total %d)", n)
	}
	c.Set(fiber.HeaderRetryAfter, "5")
	return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "Servidor ocupado, tente de novo em instantes"})
}

// ── Cache dos GETs públicos ─────────────────────────────────────────────────────

const (
	cacheMaxEntries = 2000
	cacheMaxBody    = 4 << 20
)

type cachedResponse struct {
	status      int
	contentType string
	body        []byte
}

type cacheEntry struct {
	resp    *cachedResponse
	expires time.Time
}

// Cache guarda respostas 200 de rotas públicas por ttl. Chave: caminho + query. Só
// serve para handlers cuja resposta não depende de quem pede. Purge descarta tudo.
type Cache struct {
	ttl     time.Duration
	mu      sync.RWMutex
	entries map[string]cacheEntry
	gen     atomic.Uint64
	flight  singleflight.Group
}

// NewCache usa PUBLIC_CACHE_TTL_SECONDS (padrão 30).
func NewCache() *Cache {
	return NewCacheTTL(time.Duration(EnvInt("PUBLIC_CACHE_TTL_SECONDS", 30)) * time.Second)
}

// NewCacheTTL: ttl <= 0 desliga o cache.
func NewCacheTTL(ttl time.Duration) *Cache {
	return &Cache{ttl: ttl, entries: map[string]cacheEntry{}}
}

func (c *Cache) get(key string) (*cachedResponse, bool) {
	c.mu.RLock()
	e, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(e.expires) {
		return nil, false
	}
	return e.resp, true
}

func (c *Cache) put(key string, gen uint64, resp *cachedResponse) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Gerado antes de um Purge: o dado pode ser o antigo, não guarda.
	if c.gen.Load() != gen {
		return
	}
	if len(c.entries) >= cacheMaxEntries {
		now := time.Now()
		for k, e := range c.entries {
			if now.After(e.expires) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= cacheMaxEntries {
			return
		}
	}
	c.entries[key] = cacheEntry{resp: resp, expires: time.Now().Add(c.ttl)}
}

// Purge descarta todas as respostas guardadas.
func (c *Cache) Purge() {
	c.mu.Lock()
	c.gen.Add(1)
	c.entries = map[string]cacheEntry{}
	c.mu.Unlock()
}

// Handler é o middleware da rota com cache (só GET): app.Get(path, cache.Handler(), h).
func (c *Cache) Handler() fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		if c.ttl <= 0 || ctx.Method() != fiber.MethodGet {
			return ctx.Next()
		}
		key := ctx.Path() + "?" + string(ctx.Request().URI().QueryString())
		if resp, ok := c.get(key); ok {
			return write(ctx, resp, "HIT")
		}

		gen := c.gen.Load()
		leader := false
		var nextErr error
		v, _, _ := c.flight.Do(key, func() (any, error) {
			// Quem chegou primeiro roda o handler na própria requisição; os outros
			// recebem a cópia da resposta.
			leader = true
			if nextErr = ctx.Next(); nextErr != nil {
				return nil, nil
			}
			res := ctx.Response()
			resp := &cachedResponse{
				status:      res.StatusCode(),
				contentType: string(res.Header.ContentType()),
				body:        append([]byte(nil), res.Body()...),
			}
			if resp.status == fiber.StatusOK && len(resp.body) <= cacheMaxBody {
				c.put(key, gen, resp)
			}
			return resp, nil
		})
		if leader {
			ctx.Set("X-Cache", "MISS")
			return nextErr
		}
		if v == nil || v.(*cachedResponse) == nil {
			// O handler do líder terminou em erro: esta requisição tenta por conta própria.
			return ctx.Next()
		}
		return write(ctx, v.(*cachedResponse), "SHARED")
	}
}

// PurgeOnWrite limpa o cache depois de toda requisição que não é leitura e que
// match aceita (nil = todas), para o site mostrar a mudança na hora.
func (c *Cache) PurgeOnWrite(match func(*fiber.Ctx) bool) fiber.Handler {
	return func(ctx *fiber.Ctx) error {
		err := ctx.Next()
		switch ctx.Method() {
		case fiber.MethodGet, fiber.MethodHead, fiber.MethodOptions:
		default:
			if match == nil || match(ctx) {
				c.Purge()
			}
		}
		return err
	}
}

func write(ctx *fiber.Ctx, resp *cachedResponse, state string) error {
	if resp.contentType != "" {
		ctx.Set(fiber.HeaderContentType, resp.contentType)
	}
	ctx.Set("X-Cache", state)
	return ctx.Status(resp.status).Send(resp.body)
}
