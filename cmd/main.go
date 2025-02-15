package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/render"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/registry"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/config"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	r := chi.NewRouter()

	registry := registry.NewRegistry(logger)

	r.Use(
		chi.Chain(
			middleware.RequestID,
			middleware.RealIP,
			middleware.Logger,
			middleware.Recoverer,
			render.SetContentType(render.ContentTypeJSON),
			cors.Handler(cors.Options{
				AllowedOrigins: []string{"http://localhost:5173", config.GetConfiguratorUrl()},
				AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
				AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
			}),
			httputil.ContextLogger(logger),
			httputil.SetHeaderRequestID,
		)...,
	)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, world!"))
	})
	r.Route("/v1", func(r chi.Router) {
		r.Use(httputil.SetVersion(1))
		r.Post("/product-set/get", registry.ProductSetHandler.Get)
		r.Post("/configuration-session/get", registry.ConfigurationSessionHandler.Get)
		r.Post("/configuration-session/update", registry.ConfigurationSessionHandler.Update)
		r.Post("/configuration-session/create", registry.ConfigurationSessionHandler.Create)
	})

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()
	log.Println("Server started on :8080")

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exiting")
}
