package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/wirawan/pg-fake/assets"
	"github.com/wirawan/pg-fake/internal/modules/auth"
	"github.com/wirawan/pg-fake/internal/modules/merchant"
	"github.com/wirawan/pg-fake/internal/modules/payment"
	"github.com/wirawan/pg-fake/internal/modules/webhook"
	"github.com/wirawan/pg-fake/internal/platform/config"
	"github.com/wirawan/pg-fake/internal/platform/database"
	"github.com/wirawan/pg-fake/internal/platform/middleware"
	platformui "github.com/wirawan/pg-fake/internal/platform/ui"
	"github.com/wirawan/pg-fake/internal/platform/ui/layouts"
)

// merchantAdapter bridges merchant.Service to payment.MerchantReader without circular imports.
type merchantAdapter struct {
	svc *merchant.Service
}

func (a *merchantAdapter) GetMerchantInfo(ctx context.Context, id string) (payment.MerchantInfo, error) {
	m, err := a.svc.GetByID(ctx, id)
	if err != nil {
		return payment.MerchantInfo{}, err
	}
	return toPaymentMerchantInfo(m), nil
}

// webhookAdapter bridges webhook.Service to payment.WebhookDispatcher without circular imports.
type webhookAdapter struct {
	svc *webhook.Service
}

func (a *webhookAdapter) Dispatch(_ context.Context, event payment.WebhookEvent) {
	a.svc.DispatchAsync(event.TransactionID, event.MerchantID, event.NotificationURL, event.Payload)
}

func toPaymentMerchantInfo(m *merchant.Merchant) payment.MerchantInfo {
	return payment.MerchantInfo{
		ID:                m.ID,
		Name:              m.Name,
		MerchantCode:      m.MerchantCode,
		ServerKey:         m.ServerKey,
		NotificationURL:   m.NotificationURL,
		FinishURL:         m.FinishURL,
		UnfinishURL:       m.UnfinishURL,
		ErrorURL:          m.ErrorURL,
		DefaultExpiryMins: m.DefaultExpiryMins,
	}
}

func extractMerchantInfo(local any) (payment.MerchantInfo, bool) {
	m, ok := local.(*merchant.Merchant)
	if !ok || m == nil {
		return payment.MerchantInfo{}, false
	}
	return toPaymentMerchantInfo(m), true
}

func main() {
	seedFlag := flag.Bool("seed", false, "seed demo merchants, transactions, and webhook logs then exit")
	flag.Parse()

	cfg := config.Load()

	db, err := database.OpenSQLite(
		cfg.DBPath,
		&merchant.Merchant{},
		&payment.Transaction{},
		&payment.TransactionItem{},
		&webhook.WebhookLog{},
	)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}

	if *seedFlag {
		if err := seedDemoData(context.Background(), db); err != nil {
			log.Fatalf("seed failed: %v", err)
		}
		log.Println("seed completed successfully")
		return
	}

	// Initialize repositories & services
	authSvc := auth.NewService(cfg)
	merchantRepo := merchant.NewRepository(db)
	merchantSvc := merchant.NewService(merchantRepo)
	webhookRepo := webhook.NewRepository(db)
	webhookSvc := webhook.NewService(webhookRepo)
	paymentRepo := payment.NewRepository(db)
	paymentSvc := payment.NewService(
		paymentRepo,
		&merchantAdapter{svc: merchantSvc},
		&webhookAdapter{svc: webhookSvc},
		cfg.BaseURL,
	)

	// Initialize handlers
	authHandler := auth.NewHandler(authSvc)
	merchantHandler := merchant.NewHandler(merchantSvc)
	webhookHandler := webhook.NewHandler(webhookSvc)
	paymentAPIHandler := payment.NewAPIHandler(paymentSvc, extractMerchantInfo)
	paymentWebHandler := payment.NewWebHandler(paymentSvc, webhookHandler.RenderSection)

	// Start background auto-expire worker
	workerCtx, workerCancel := context.WithCancel(context.Background())
	defer workerCancel()
	payment.StartExpireWorker(workerCtx, paymentSvc, 30*time.Second)

	app := fiber.New(fiber.Config{
		AppName: "pg-fake",
	})

	app.Use(recover.New())
	app.Use(logger.New())

	// Serve embedded static assets (app.css, htmx.min.js, alpine.min.js, snap.js, img/*)
	app.Use("/assets", filesystem.New(filesystem.Config{
		Root: http.FS(assets.FS),
	}))

	// Serve root /favicon.ico to avoid 404s from browser auto-requests
	app.Get("/favicon.ico", func(c *fiber.Ctx) error {
		data, err := assets.FS.ReadFile("img/favicon.ico")
		if err != nil {
			return c.SendStatus(fiber.StatusNotFound)
		}
		c.Set(fiber.HeaderContentType, "image/x-icon")
		return c.Send(data)
	})

	// Midtrans-compatible Snap JS endpoint
	app.Get("/snap/snap.js", func(c *fiber.Ctx) error {
		data, err := assets.FS.ReadFile("js/snap.js")
		if err != nil {
			return c.SendStatus(fiber.StatusNotFound)
		}
		c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJavaScriptCharsetUTF8)
		return c.Send(data)
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"app":    "pg-fake",
		})
	})

	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/admin")
	})
	app.Get("/docs", func(c *fiber.Ctx) error {
		return c.Redirect("/admin/docs")
	})

	// Public auth & Snap checkout routes
	authHandler.RegisterRoutes(app)
	paymentWebHandler.RegisterPublicRoutes(app)

	// Midtrans-compatible REST API routes (Basic Auth with Server Key)
	paymentAPIHandler.RegisterRoutes(app, middleware.MidtransBasicAuth(merchantSvc))

	// Protected Admin Dashboard routes
	adminGroup := app.Group("/admin", middleware.RequireAdminSession(cfg.SessionSecret))
	adminGroup.Get("/", func(c *fiber.Ctx) error {
		merchantCount, _ := merchantSvc.Count(c.UserContext())
		txStats, _ := paymentSvc.GetStats(c.UserContext())
		return platformui.Render(c, fiber.StatusOK, layouts.OverviewPage(layouts.OverviewStats{
			Merchants:  merchantCount,
			TotalTx:    txStats.Total,
			Pending:    txStats.Pending,
			Settlement: txStats.Settlement,
			Failed:     txStats.Failed,
			BaseURL:    cfg.BaseURL,
		}))
	})
	adminGroup.Get("/docs", func(c *fiber.Ctx) error {
		return platformui.Render(c, fiber.StatusOK, layouts.DocsPage(cfg.BaseURL))
	})
	merchantHandler.RegisterAdminRoutes(adminGroup)
	paymentWebHandler.RegisterAdminRoutes(adminGroup)
	webhookHandler.RegisterAdminRoutes(adminGroup)

	go func() {
		log.Printf("pg-fake listening on %s", cfg.BaseURL)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Printf("server stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("shutting down pg-fake...")
	workerCancel()
	if err := app.Shutdown(); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
