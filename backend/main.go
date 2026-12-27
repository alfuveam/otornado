package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"otornado-backend/internal/auth"
	"otornado-backend/internal/database"
	"otornado-backend/internal/handlers"
	"otornado-backend/internal/migrations"
	"otornado-backend/internal/models"
	"otornado-backend/internal/resilience"
	elninoservice "otornado-backend/internal/services/elnino"

	jwtware "github.com/gofiber/contrib/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/joho/godotenv"
)

func main() {
	// "main healthcheck": usado pelo healthcheck do Docker. Sai 0 se a API responde.
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8201"
		}
		os.Exit(resilience.Healthcheck("http://127.0.0.1:" + port + "/v1/health"))
	}

	// Carrega variáveis de ambiente (pode ignorar erro se rodar pelo docker e já existirem)
	_ = godotenv.Load()

	auth.Init()
	if os.Getenv("TURNSTILE_SECRET_KEY") == "" {
		log.Println("AVISO: TURNSTILE_SECRET_KEY vazio; login e cadastro por e-mail ficam desativados")
	}

	// Conecta ao banco de dados e aplica migrações pendentes
	ctx := context.Background()
	pool := database.Connect(ctx)
	defer pool.Close()

	if err := migrations.Up(ctx, pool); err != nil {
		log.Fatal("Failed to apply database migrations: ", err)
	}

	// Inicia rotina de sincronização em segundo plano do El Niño (NOAA + Notícias)
	elninoservice.StartBackgroundSync()

	// Timeouts do servidor: cliente lento não prende conexão para sempre.
	app := fiber.New(resilience.Config())

	app.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins(),
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Requested-With",
		AllowMethods:     "GET, POST, HEAD, PUT, DELETE, PATCH, OPTIONS",
		AllowCredentials: true,
	}))

	// Proteção contra picos: acima de MAX_INFLIGHT_REQUESTS em andamento, 503 rápido em
	// vez de fila infinita. GETs públicos (iguais para todo visitante) ficam alguns
	// segundos em memória; escrita que muda dado público limpa o cache.
	cache := resilience.NewCache()
	pub := cache.Handler()
	app.Use(resilience.LoadShed(resilience.EnvInt("MAX_INFLIGHT_REQUESTS", 200), 3*time.Second,
		func(c *fiber.Ctx) bool { return c.Path() == "/v1/health" }))
	app.Use(cache.PurgeOnWrite(purgesPublicCache))
	app.Get("/v1/health", resilience.Health)

	// Auth Routes
	app.Post("/v1/auth/google/verify", handlers.AuthGoogleVerifyHandler)
	// Limite por IP contra força bruta de senha e criação de contas em massa
	authLimiter := limiter.New(limiter.Config{Max: 10, Expiration: time.Minute, KeyGenerator: handlers.ClientIP})
	app.Post("/v1/auth/register", authLimiter, handlers.AuthRegisterHandler)
	app.Post("/v1/auth/login", authLimiter, handlers.AuthLoginHandler)
	app.Post("/v1/auth/recovery", authLimiter, handlers.AuthRecoveryHandler)
	app.Post("/v1/auth/recovery/reset", authLimiter, handlers.AuthRecoveryResetHandler)

	// Public Report Routes
	app.Get("/v1/reports/public", pub, handlers.GetPublicReportsHandler)
	app.Get("/v1/reports/:id", handlers.GetReportByIDHandler)
	app.Get("/v1/templates", pub, handlers.GetTemplatesHandler)
	app.Get("/v1/templates/:id", pub, handlers.GetTemplateHandler)

	// Public El Niño & ENOS Routes
	app.Get("/v1/elnino/status", pub, handlers.GetElNinoStatusHandler)
	app.Get("/v1/elnino/news", pub, handlers.GetElNinoNewsHandler)

	app.Post("/v1/survey/action", limiter.New(limiter.Config{Max: 180, Expiration: time.Minute}), handlers.SurveyAction)

	// JWT Middleware for protected routes
	jwtMiddleware := jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: auth.JWTSecret},
	})

	// Protected Group (Requires JWT + Active non-blocked user)
	apiProtected := app.Group("/v1", jwtMiddleware, handlers.CheckActiveUserMiddleware)

	// Protected Routes for users
	apiProtected.Get("/auth/me", handlers.AuthMeHandler)
	apiProtected.Get("/reports/me", handlers.GetMyReportsHandler)
	apiProtected.Post("/templates", handlers.CreateTemplateHandler)
	apiProtected.Post("/templates/:id/use", handlers.UseTemplateHandler)
	apiProtected.Put("/templates/:id", handlers.UpdateTemplateHandler)
	apiProtected.Delete("/templates/:id", handlers.DeleteTemplateHandler)
	apiProtected.Post("/templates/:id/edit", handlers.EditTemplateHandler)
	apiProtected.Get("/templates/:id/versions", handlers.ListTemplateVersionsHandler)
	apiProtected.Get("/templates/:id/versions/:version", handlers.GetTemplateVersionHandler)
	apiProtected.Post("/templates/:id/versions/:version/restore", handlers.RestoreTemplateVersionHandler)

	apiProtected.Post("/generate", handlers.GenerateReportHandler)
	apiProtected.Post("/improve", handlers.ImproveContentHandler)
	apiProtected.Post("/elnino/sync", handlers.SyncElNinoHandler)
	apiProtected.Post("/reports", handlers.SaveReportHandler)
	apiProtected.Put("/reports/:id", handlers.UpdateReportHandler)
	apiProtected.Delete("/reports/:id", handlers.DeleteReportHandler)

	// Admin / Moderation Routes (Accessible by admin and community_manager)
	modGroup := apiProtected.Group("/admin", handlers.RequireRoleMiddleware(models.RoleAdmin, models.RoleCommunityManager))
	modGroup.Get("/users", handlers.GetAdminUsersHandler)
	modGroup.Patch("/users/:id/block", handlers.BlockUserHandler)
	modGroup.Get("/reports", handlers.GetAdminReportsHandler)
	modGroup.Patch("/reports/:id/block", handlers.BlockReportHandler)

	// Admin-only Routes (Only admin can change user roles)
	adminOnlyGroup := apiProtected.Group("/admin", handlers.RequireRoleMiddleware(models.RoleAdmin))
	adminOnlyGroup.Patch("/users/:id/role", handlers.UpdateUserRoleHandler)
	adminOnlyGroup.Get("/survey/templates", handlers.ListSurveyTemplates)
	adminOnlyGroup.Post("/survey/templates", handlers.SaveSurveyTemplate)
	adminOnlyGroup.Put("/survey/templates/:id", handlers.SaveSurveyTemplate)
	adminOnlyGroup.Delete("/survey/templates/:id", handlers.DeleteSurveyTemplate)
	adminOnlyGroup.Get("/survey/:id/results", handlers.GetSurveyResults)
	adminOnlyGroup.Get("/survey/access", handlers.ListSurveyAccess)
	adminOnlyGroup.Post("/survey/invites", handlers.CreateSurveyInvites)
	adminOnlyGroup.Get("/survey/participants", handlers.ListSurveyParticipants)
	adminOnlyGroup.Post("/survey/invites/:id/revoke", handlers.RevokeSurveyInvite)
	adminOnlyGroup.Get("/survey/export", handlers.ExportSurvey)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8201"
	}
	log.Println("Server running on port " + port)
	log.Fatal(app.Listen(":" + port))
}

// purgesPublicCache: login, cadastro, geração por IA e respostas da pesquisa não mudam
// relatórios, modelos nem dados do El Niño; as outras escritas limpam o cache.
func purgesPublicCache(c *fiber.Ctx) bool {
	p := c.Path()
	return !strings.HasPrefix(p, "/v1/auth/") && p != "/v1/improve" && p != "/v1/generate" && p != "/v1/survey/action"
}

// allowedOrigins lê CORS_ALLOWED_ORIGINS (lista separada por vírgula);
// sem ela, só os endereços de desenvolvimento são aceitos. As origens do app
// Android/iOS (Capacitor) entram sempre: são fixas e o login é por Bearer.
func allowedOrigins() string {
	origins := os.Getenv("CORS_ALLOWED_ORIGINS")
	if origins == "" {
		origins = "https://otornado.com.br, http://localhost:8202, http://127.0.0.1:8202"
	}
	return origins + ", " + appOrigins
}

const appOrigins = "https://localhost, capacitor://localhost"
