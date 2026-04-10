package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/stellara/backend/internal/adapter/handler"
	"github.com/stellara/backend/internal/adapter/handler/middleware"
	"github.com/stellara/backend/internal/adapter/repository/pgstore"
	redisstore "github.com/stellara/backend/internal/adapter/repository/rediscache"
	"github.com/stellara/backend/internal/config"
	"github.com/stellara/backend/internal/usecase/auth"
	"github.com/stellara/backend/internal/usecase/chart"
	"github.com/stellara/backend/internal/usecase/friendship"
	"github.com/stellara/backend/internal/usecase/horoscope"
	"github.com/stellara/backend/internal/usecase/notification"
	"github.com/stellara/backend/internal/usecase/subscription"
	"github.com/stellara/backend/pkg/jwt"
	"github.com/stellara/backend/pkg/metrics"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// PostgreSQL
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.DB.User, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name, cfg.DB.SSLMode)
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		slog.Error("failed to ping database", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to PostgreSQL")

	// Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer rdb.Close()

	if err := rdb.Ping(ctx).Err(); err != nil {
		slog.Error("failed to connect to Redis", "error", err)
		os.Exit(1)
	}
	slog.Info("connected to Redis")

	// Repositories
	userRepo := pgstore.NewUserRepository(pool)
	chartRepo := pgstore.NewChartRepository(pool)
	friendRepo := pgstore.NewFriendshipRepository(pool)
	subRepo := pgstore.NewSubscriptionRepository(pool)
	notifRepo := pgstore.NewNotificationRepository(pool)
	tokenRepo := pgstore.NewRefreshTokenRepository(pool)
	horoscopeRepo := pgstore.NewHoroscopeRepository(pool)

	// Cache
	cache := redisstore.NewCacheRepository(rdb)

	// JWT Manager
	jwtManager := jwt.NewManager(cfg.JWT.Secret, cfg.JWT.AccessExpiry, cfg.JWT.RefreshExpiry)

	// Use Cases
	authUC := auth.NewUseCase(userRepo, tokenRepo, cache, jwtManager, cfg.OAuth)
	chartUC := chart.NewUseCase(chartRepo, cache, cfg.Ephem)
	friendUC := friendship.NewUseCase(friendRepo, userRepo, cache)
	subUC := subscription.NewUseCase(subRepo, cache, cfg.IAP)
	horoscopeUC := horoscope.NewUseCase(horoscopeRepo, cache)
	notifUC := notification.NewUseCase(notifRepo, cache)

	// Router
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "Accept-Language", "X-Timezone"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Auth middleware
	authMW := middleware.NewAuthMiddleware(jwtManager)
	premiumMW := middleware.NewSubscriptionGate(cache)

	// Metrics middleware
	r.Use(middleware.MetricsMiddleware)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Prometheus metrics endpoint
	r.Handle("/metrics", metrics.Handler())

	// API v1
	r.Route("/api/v1", func(r chi.Router) {
		// Auth (public)
		authHandler := handler.NewAuthHandler(authUC)
		r.Post("/auth/google", authHandler.GoogleSignIn)
		r.Post("/auth/apple", authHandler.AppleSignIn)
		r.Post("/auth/refresh", authHandler.RefreshToken)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(authMW.Authenticate)

			// Auth (protected)
			r.Post("/auth/logout", authHandler.Logout)
			r.Delete("/auth/account", authHandler.DeleteAccount)

			// User
			userHandler := handler.NewUserHandler(authUC)
			r.Get("/users/me", userHandler.GetProfile)
			r.Patch("/users/me", userHandler.UpdateProfile)

			// Charts
			chartHandler := handler.NewChartHandler(chartUC)
			r.Post("/charts", chartHandler.Create)
			r.Get("/charts/me", chartHandler.GetMy)
			r.Get("/charts/me/houses", chartHandler.GetHouses)
			r.Get("/charts/me/transits", chartHandler.GetTransits)

			// Horoscope
			horoscopeHandler := handler.NewHoroscopeHandler(horoscopeUC)
			r.Get("/horoscopes/daily", horoscopeHandler.GetDaily)
			r.Get("/horoscopes/daily/{date}", horoscopeHandler.GetByDate)

			// Friends
			friendHandler := handler.NewFriendHandler(friendUC)
			r.Get("/friends", friendHandler.List)
			r.Post("/friends/request", friendHandler.SendRequest)
			r.Post("/friends/accept/{id}", friendHandler.Accept)
			r.Delete("/friends/{id}", friendHandler.Remove)
			r.Get("/friends/requests", friendHandler.PendingRequests)
			r.Post("/friends/code", friendHandler.GenerateCode)
			r.Get("/friends/code/{code}", friendHandler.ResolveCode)

			// Compatibility (premium)
			compatHandler := handler.NewCompatibilityHandler(chartUC)
			r.Get("/compatibility/{friendID}", compatHandler.GetFull)
			r.Group(func(r chi.Router) {
				r.Use(premiumMW.RequirePremium)
				r.Get("/compatibility/{friendID}/physical", compatHandler.GetPhysical)
				r.Get("/compatibility/{friendID}/emotional", compatHandler.GetEmotional)
				r.Get("/compatibility/{friendID}/mental", compatHandler.GetMental)
			})

			// Notifications
			notifHandler := handler.NewNotificationHandler(notifUC)
			r.Get("/notifications", notifHandler.List)
			r.Patch("/notifications/{id}/read", notifHandler.MarkRead)
			r.Post("/notifications/push-token", notifHandler.RegisterToken)
			r.Delete("/notifications/push-token/{token}", notifHandler.UnregisterToken)
			r.Get("/notifications/preferences", notifHandler.GetPreferences)
			r.Patch("/notifications/preferences", notifHandler.UpdatePreferences)

			// Subscriptions
			subHandler := handler.NewSubscriptionHandler(subUC)
			r.Get("/users/me/subscription", subHandler.GetStatus)
			r.Post("/subscriptions/apple/verify", subHandler.VerifyApple)
			r.Post("/subscriptions/google/verify", subHandler.VerifyGoogle)
		})

		// Webhooks (verified by signature, not JWT)
		subHandler := handler.NewSubscriptionHandler(subUC)
		r.Post("/subscriptions/apple/webhook", subHandler.AppleWebhook)
		r.Post("/subscriptions/google/webhook", subHandler.GoogleWebhook)
	})

	// Server
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		slog.Info("server starting", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
	}
	slog.Info("server stopped")
}
