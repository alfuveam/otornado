package resilience

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
)

func do(t *testing.T, app *fiber.App, method, url string) (*http.Response, string) {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest(method, url, nil), 5000)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

// try é do sem t.Fatal, para usar dentro de goroutines.
func try(app *fiber.App, method, url string) (int, string, error) {
	resp, err := app.Test(httptest.NewRequest(method, url, nil), 5000)
	if err != nil {
		return 0, "", err
	}
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), nil
}

func TestCacheHitPurgeAndQuery(t *testing.T) {
	c := NewCacheTTL(time.Minute)
	var calls atomic.Int32
	app := fiber.New()
	app.Get("/x", c.Handler(), func(ctx *fiber.Ctx) error {
		calls.Add(1)
		return ctx.JSON(fiber.Map{"q": ctx.Query("q")})
	})

	if r, b := do(t, app, "GET", "/x?q=a"); r.Header.Get("X-Cache") != "MISS" || b != `{"q":"a"}` {
		t.Fatalf("1ª: %q %q", r.Header.Get("X-Cache"), b)
	}
	if r, b := do(t, app, "GET", "/x?q=a"); r.Header.Get("X-Cache") != "HIT" || b != `{"q":"a"}` || r.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("2ª: %q %q %q", r.Header.Get("X-Cache"), b, r.Header.Get("Content-Type"))
	}
	if _, b := do(t, app, "GET", "/x?q=b"); b != `{"q":"b"}` {
		t.Fatalf("query diferente veio do cache: %q", b)
	}
	if calls.Load() != 2 {
		t.Fatalf("handler rodou %d vezes, esperado 2", calls.Load())
	}
	c.Purge()
	do(t, app, "GET", "/x?q=a")
	if calls.Load() != 3 {
		t.Fatalf("depois do Purge devia rodar de novo (rodou %d)", calls.Load())
	}
}

func TestCacheSkipsErrors(t *testing.T) {
	c := NewCacheTTL(time.Minute)
	var calls atomic.Int32
	app := fiber.New()
	app.Get("/404", c.Handler(), func(ctx *fiber.Ctx) error {
		calls.Add(1)
		return ctx.Status(404).JSON(fiber.Map{"error": "x"})
	})
	app.Get("/err", c.Handler(), func(ctx *fiber.Ctx) error {
		calls.Add(1)
		return errors.New("falhou")
	})
	for i := 0; i < 2; i++ {
		if r, _ := do(t, app, "GET", "/404"); r.StatusCode != 404 {
			t.Fatalf("status %d", r.StatusCode)
		}
		if r, _ := do(t, app, "GET", "/err"); r.StatusCode != 500 {
			t.Fatalf("erro devolvido virou %d", r.StatusCode)
		}
	}
	if calls.Load() != 4 {
		t.Fatalf("erro não pode ir para o cache (rodou %d)", calls.Load())
	}
}

func TestCacheSingleflight(t *testing.T) {
	c := NewCacheTTL(time.Minute)
	var calls atomic.Int32
	release := make(chan struct{})
	app := fiber.New()
	app.Get("/x", c.Handler(), func(ctx *fiber.Ctx) error {
		calls.Add(1)
		<-release
		return ctx.SendString("ok")
	})
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if code, b, err := try(app, "GET", "/x"); err != nil || code != 200 || b != "ok" {
				t.Errorf("%d %q %v", code, b, err)
			}
		}()
	}
	time.Sleep(200 * time.Millisecond)
	close(release)
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("handler rodou %d vezes, esperado 1", calls.Load())
	}
}

func TestPurgeOnWrite(t *testing.T) {
	c := NewCacheTTL(time.Minute)
	c.put("k", c.gen.Load(), &cachedResponse{status: 200})
	app := fiber.New()
	app.Use(c.PurgeOnWrite(func(ctx *fiber.Ctx) bool { return ctx.Path() != "/v1/auth/login" }))
	app.All("/*", func(ctx *fiber.Ctx) error { return nil })

	do(t, app, "GET", "/v1/templates")
	do(t, app, "POST", "/v1/auth/login")
	if _, ok := c.get("k"); !ok {
		t.Fatal("GET ou escrita fora do filtro não devem limpar o cache")
	}
	do(t, app, "PUT", "/v1/templates/1")
	if _, ok := c.get("k"); ok {
		t.Fatal("escrita deve limpar o cache")
	}
}

func TestLoadShed(t *testing.T) {
	block := make(chan struct{})
	started := make(chan struct{}, 1)
	app := fiber.New()
	app.Use(LoadShed(1, 20*time.Millisecond, func(c *fiber.Ctx) bool { return c.Path() == "/v1/health" }))
	app.Get("/v1/health", Health)
	app.Get("/slow", func(c *fiber.Ctx) error {
		started <- struct{}{}
		<-block
		return nil
	})
	go try(app, "GET", "/slow")
	<-started

	r, _ := do(t, app, "GET", "/slow")
	if r.StatusCode != 503 || r.Header.Get("Retry-After") == "" {
		t.Fatalf("com o teto cheio esperava 503 com Retry-After, veio %d", r.StatusCode)
	}
	if r, b := do(t, app, "GET", "/v1/health"); r.StatusCode != 200 || b != "ok" {
		t.Fatalf("health com o teto cheio: %d %q", r.StatusCode, b)
	}
	close(block)
}

func TestHealthcheck(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer ok.Close()
	if Healthcheck(ok.URL) != 0 {
		t.Fatal("200 devia dar 0")
	}
	if Healthcheck("http://127.0.0.1:1/") != 1 {
		t.Fatal("sem servidor devia dar 1")
	}
}
