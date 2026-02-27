package server

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"ecoloop/backend/internal/auth"
	"ecoloop/backend/internal/config"
	"ecoloop/backend/internal/routers"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func New(cfg config.App) (*http.Server, error) {
	db, err := sql.Open("pgx", cfg.Database.URL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	repo := auth.NewPostgresUserRepository(db)
	if err := repo.EnsureSchema(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ensure users schema: %w", err)
	}

	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.TTL)
	authService := auth.NewService(repo, jwtManager)

	srv := &http.Server{
		Addr:    cfg.HTTP.Addr,
		Handler: routers.New(authService, loadOpenAPISpec()),
	}
	srv.RegisterOnShutdown(func() {
		_ = db.Close()
	})
	return srv, nil
}

func NewForTests(addr string) *http.Server {
	repo := auth.NewInMemoryUserRepository()
	jwtManager := auth.NewJWTManager("test-secret", 24*time.Hour)
	authService := auth.NewService(repo, jwtManager)

	return &http.Server{
		Addr:    addr,
		Handler: routers.New(authService, loadOpenAPISpec()),
	}
}

func loadOpenAPISpec() []byte {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return nil
	}

	specPath := filepath.Clean(filepath.Join(filepath.Dir(currentFile), "..", "..", "api", "openapi", "openapi.yaml"))
	spec, err := os.ReadFile(specPath)
	if err != nil {
		return nil
	}
	return spec
}
