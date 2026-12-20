package app

import (
	stdctx "context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/tnurhidayah24/testing-golang-migration/app/config"
	"github.com/tnurhidayah24/testing-golang-migration/app/context"
	"github.com/tnurhidayah24/testing-golang-migration/app/database/migration"
	authRepo "github.com/tnurhidayah24/testing-golang-migration/app/database/repo/auth"
	"github.com/tnurhidayah24/testing-golang-migration/app/database/seeder"
	"github.com/tnurhidayah24/testing-golang-migration/app/exception"
	auth "github.com/tnurhidayah24/testing-golang-migration/app/graphql/resolver/auth"
	"github.com/tnurhidayah24/testing-golang-migration/app/graphql/schema"
	"github.com/tnurhidayah24/testing-golang-migration/app/jobs"
	"github.com/tnurhidayah24/testing-golang-migration/app/logger"
	authService "github.com/tnurhidayah24/testing-golang-migration/app/service/auth"
	"github.com/tnurhidayah24/testing-golang-migration/app/utils"

	"github.com/gin-gonic/gin"
	"github.com/graphql-go/handler"
)

type App struct {
	server     *http.Server
	pool       *sql.DB
	draining   atomic.Bool
	runCleanup func(stdctx.Context)
}

func New(cfg config.Config) (*App, error) {
	db, err := utils.ConnectDB(cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("database initialization: %w", err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, err
	}
	initialized := false
	defer func() {
		if !initialized {
			pool.Close()
		}
	}()
	a := &App{pool: pool}
	action := "check"
	if cfg.API.Development {
		action = "up"
	}
	if err := migration.Run(db, action, io.Discard); err != nil {
		return nil, fmt.Errorf("migration: %w", err)
	}
	if cfg.API.Development {
		if err := seeder.Seed(db); err != nil {
			return nil, fmt.Errorf("development seed: %w", err)
		}
	}
	sessions := authService.New(authRepo.New(db), cfg.Auth)
	gqlSchema, policies, prepareCtx, err := schema.InitGraphQLSchema(db)
	if err != nil {
		return nil, fmt.Errorf("GraphQL schema: %w", err)
	}
	api := context.GraphQL(gqlSchema, policies, prepareCtx, auth.New(sessions), sessions, cfg.API)
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.SetTrustedProxies(nil)
	router.Use(logger.Requests, gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, _ any) { c.Abort(); exception.Write(c.Writer, exception.ErrInternal) }))
	router.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	router.GET("/ready", func(c *gin.Context) {
		ctx, cancel := stdctx.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if a.draining.Load() || pool.PingContext(ctx) != nil {
			c.JSON(503, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(200, gin.H{"status": "ready"})
	})
	router.POST("/", gin.WrapH(api))
	if cfg.API.Development {
		playground := handler.New(&handler.Config{Schema: &gqlSchema, Playground: true})
		router.GET("/", func(c *gin.Context) {
			// The library executes URL queries before rendering Playground.
			if c.Request.URL.RawQuery != "" {
				exception.Write(c.Writer, exception.ErrValidation)
				return
			}
			c.Request.Header.Set("Accept", "text/html")
			c.Header("Cache-Control", "no-store")
			c.Header("Content-Security-Policy", "upgrade-insecure-requests; default-src 'none'; script-src 'unsafe-inline' https://cdn.jsdelivr.net/npm/graphql-playground-react/build/static/js/middleware.js; style-src 'unsafe-inline' https://cdn.jsdelivr.net https://fonts.googleapis.com; font-src data: https://fonts.gstatic.com https://cdn.jsdelivr.net; img-src data: https://cdn.jsdelivr.net; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
			c.Header("Referrer-Policy", "no-referrer")
			playground.ServeHTTP(c.Writer, c.Request)
		})
	}
	server := &http.Server{
		Addr:              cfg.API.Address,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      cfg.API.QueryTimeout + 15*time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
	a.server = server
	a.runCleanup = func(ctx stdctx.Context) {
		jobs.RunSessionCleanup(ctx, cfg.Cleanup, sessions.CleanupSessions)
	}
	initialized = true
	return a, nil
}

func (a *App) Run() error {
	ctx, stop := signal.NotifyContext(stdctx.Background(), os.Interrupt, syscall.SIGTERM)
	defer a.pool.Close()
	cleanupDone := make(chan struct{})
	go func() {
		defer close(cleanupDone)
		a.runCleanup(ctx)
	}()
	defer func() {
		stop()
		<-cleanupDone
	}()
	done := make(chan error, 1)
	go func() { done <- a.server.ListenAndServe() }()
	slog.Info("server_start", "address", a.server.Addr)
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		a.draining.Store(true)
		slog.Info("server_draining")
		shutdown, cancel := stdctx.WithTimeout(stdctx.Background(), 15*time.Second)
		defer cancel()
		if err := a.server.Shutdown(shutdown); err != nil {
			a.server.Close()
			return err
		}
		return nil
	}
}
