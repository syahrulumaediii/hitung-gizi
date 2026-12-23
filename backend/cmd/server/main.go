package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"hitung-gizi-api/internal/calculator"
	"hitung-gizi-api/internal/calculator/antropometri"
	"hitung-gizi-api/internal/calculator/asupan"
	"hitung-gizi-api/internal/calculator/kebutuhan"
	"hitung-gizi-api/internal/calculator/klinis"
	"hitung-gizi-api/internal/calculator/menu"
	"hitung-gizi-api/internal/calculator/skrining"
	"hitung-gizi-api/internal/config"
	"hitung-gizi-api/internal/data"
	"hitung-gizi-api/internal/database"
	"hitung-gizi-api/internal/handler"
	"hitung-gizi-api/internal/middleware"
	"hitung-gizi-api/internal/model"
	"hitung-gizi-api/internal/repository"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.NewMySQL(cfg.DSN())
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	defer db.Close()

	// Repositories
	userRepo := repository.NewUserRepository(db)
	calcRepo := repository.NewCalculatorRepository(db)

	// Calculator Registry (Fase 2 + 4 + 5 + 6 + 7 + 8 + 9: 44/44 calculators!)
	calcRegistry := calculator.NewRegistry()
	calcRegistry.Register(antropometri.NewStatusGiziBalita())
	calcRegistry.Register(antropometri.NewStatusGiziAnakRemaja())
	calcRegistry.Register(antropometri.NewUsiaTinggiBBIAnak())
	calcRegistry.Register(antropometri.NewStatusGiziDewasa())
	calcRegistry.Register(antropometri.NewPerubahanBB())
	calcRegistry.Register(antropometri.NewEstimasiTB())
	calcRegistry.Register(antropometri.NewKoreksiEdemaAsites())
	calcRegistry.Register(antropometri.NewKoreksiAmputasi())
	calcRegistry.Register(antropometri.NewLilaPersenLemak())
	calcRegistry.Register(antropometri.NewEstimasiBB())
	calcRegistry.Register(antropometri.NewStatusGiziIbuHamil())
	calcRegistry.Register(kebutuhan.NewKebutuhanGiziDewasa())
	calcRegistry.Register(kebutuhan.NewKebutuhanBalita())
	calcRegistry.Register(kebutuhan.NewKebutuhanAnakRemaja())
	calcRegistry.Register(kebutuhan.NewKebutuhanCairan())
	calcRegistry.Register(kebutuhan.NewKebutuhanBumilBusui())
	calcRegistry.Register(skrining.NewMST())
	calcRegistry.Register(skrining.NewMUST())
	calcRegistry.Register(skrining.NewSTRONGkids())
	calcRegistry.Register(skrining.NewSNAQ())
	calcRegistry.Register(skrining.NewMNASF())
	calcRegistry.Register(skrining.NewPNST())
	calcRegistry.Register(skrining.NewSTAMP())
	calcRegistry.Register(skrining.NewPYMS())
	calcRegistry.Register(skrining.NewMNUTRIC())
	calcRegistry.Register(skrining.NewNRI())
	calcRegistry.Register(skrining.NewPNRS())
	calcRegistry.Register(skrining.NewSCAN())
	calcRegistry.Register(skrining.NewNRS2002())
	calcRegistry.Register(skrining.NewMNAFull())
	calcRegistry.Register(skrining.NewSGA())
	calcRegistry.Register(skrining.NewSGA7())
	calcRegistry.Register(skrining.NewMIS())
	calcRegistry.Register(skrining.NewPGSGASF())
	calcRegistry.Register(skrining.NewPGSGAFull())
	calcRegistry.Register(skrining.NewGLIM())
	calcRegistry.Register(klinis.NewEGFRKreatinin())
	calcRegistry.Register(klinis.NewKalkulatorEnteral())
	calcRegistry.Register(klinis.NewKalkulatorParenteral())
	calcRegistry.Register(asupan.NewPersenAsupan())
	calcRegistry.Register(asupan.NewPorsiPenukarDBMP())
	calcRegistry.Register(asupan.NewNilaiGiziBahan())
	calcRegistry.Register(menu.NewMealPlanOtomatis())
	calcRegistry.Register(menu.NewResepEnteralBlender())

	// Handlers
	authHandler := handler.NewAuthHandler(userRepo, cfg.JWTSecret, cfg.JWTExpiresHours)
	calcHandler := handler.NewCalculatorHandler(calcRepo, calcRegistry)
	adminHandler := handler.NewAdminHandler(userRepo, calcRepo)

	app := fiber.New(fiber.Config{
		AppName: "Hitung Gizi API",
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Get("/me", middleware.RequireAuth(cfg.JWTSecret), authHandler.Me)

	// Food search autocomplete (embedded TKPI)
	api.Get("/foods", func(c *fiber.Ctx) error {
		items, err := data.SearchTKPI(c.Query("q"), 20)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"items": items})
	})

	// Public catalog & protected calculate
	calcs := api.Group("/calculators")
	calcs.Get("/", calcHandler.List)
	calcs.Get("/:slug", calcHandler.Detail)
	calcs.Post("/:slug/calculate",
		middleware.RequireAuth(cfg.JWTSecret),
		middleware.RequireRole(model.RoleUser, model.RoleAdmin),
		calcHandler.Calculate,
	)

	// Admin-only routes
	admin := api.Group("/admin",
		middleware.RequireAuth(cfg.JWTSecret),
		middleware.RequireRole(model.RoleAdmin),
	)
	admin.Get("/users", adminHandler.ListUsers)
	admin.Patch("/users/:id", adminHandler.UpdateUser)
	admin.Get("/calculators", adminHandler.ListCalculators)
	admin.Post("/calculators", adminHandler.CreateCalculator)
	admin.Patch("/calculators/:slug", adminHandler.UpdateCalculatorStatus)

	// Serve frontend static files (when running from backend/)
	if _, err := os.Stat("../frontend"); err == nil {
		app.Static("/", "../frontend")
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-quit
		log.Println("shutting down server...")
		_ = app.Shutdown()
	}()

	addr := ":" + cfg.AppPort
	log.Printf("Hitung Gizi API listening on %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
