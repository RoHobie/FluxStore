package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	"github.com/joho/godotenv"

	"fluxstore/db"
	"fluxstore/handlers"
	"fluxstore/types"
)

func main() {
	_ = godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// ── DB ────────────────────────────────────────────────────────────────────
	if err := db.Connect(); err != nil {
		slog.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.RunSchema(); err != nil {
		slog.Error("schema run failed", "err", err)
		os.Exit(1)
	}
	slog.Info("database ready")

	// ── Redis ─────────────────────────────────────────────────────────────────
	if err := initRedis(); err != nil {
		slog.Error("redis connect failed", "err", err)
		os.Exit(1)
	}
	defer closeRedis()
	slog.Info("redis ready")

	// ── Router ────────────────────────────────────────────────────────────────
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(structuredLogger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(corsMiddleware)

	r.Get("/health", handlers.HandleHealth)

	r.Route("/api/v1", func(r chi.Router) {
		// Auth
		r.Post("/auth/register", handlers.HandleRegister)
		r.Post("/auth/login", handlers.HandleLogin)

		// Products - public
		r.Get("/products", handlers.HandleListProducts)
		r.Get("/products/{id}", handlers.HandleGetProduct)

		// Categories - public
		r.Get("/categories", handlers.HandleListCategories)

		// Cart - authenticated customers
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Use(requireRole(types.RoleCustomer, types.RoleAdmin))
			r.Get("/cart", handlers.HandleGetCart)
			r.Post("/cart", handlers.HandleAddToCart)
			r.Put("/cart/{productID}", handlers.HandleUpdateCartItem)
			r.Delete("/cart/{productID}", handlers.HandleRemoveFromCart)
			r.Delete("/cart", handlers.HandleClearCart)
		})

		// Orders - authenticated
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Use(httprate.LimitByIP(50, time.Minute)) // 50 req/min on order endpoints
			r.Post("/orders", handlers.HandleCreateOrder)
			r.Get("/orders", handlers.HandleGetMyOrders)
			r.Get("/orders/{id}", handlers.HandleGetOrder)
		})

		// Admin
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware)
			r.Use(requireRole(types.RoleAdmin))
			r.Post("/products", handlers.HandleCreateProduct)
			r.Put("/products/{id}", handlers.HandleUpdateProduct)
			r.Delete("/products/{id}", handlers.HandleDeleteProduct)
			r.Get("/admin/orders", handlers.HandleAdminListOrders)
			r.Put("/admin/orders/{id}/status", handlers.HandleUpdateOrderStatus)
		})
	})

	// ── Server ────────────────────────────────────────────────────────────────
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("server starting", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "err", err)
	}
	slog.Info("server stopped")
}

// Initialize handlers with dependencies
func init() {
	handlers.InitRedis(rdb)
	handlers.HashPassword = hashPassword
	handlers.CheckPassword = checkPassword
	handlers.GenerateToken = generateToken
	handlers.ValidateReg = validate
	handlers.IsDuplicateErr = isDuplicateKeyError
}
