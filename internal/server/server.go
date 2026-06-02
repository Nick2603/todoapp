package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	_ "net/http/pprof" // registers /debug/pprof/* handlers on http.DefaultServeMux
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/cors"

	"github.com/todoapp/internal/middleware"

	statsRepo "github.com/todoapp/internal/statistics/repository"
	statsService "github.com/todoapp/internal/statistics/service"
	statsTransport "github.com/todoapp/internal/statistics/transport"

	taskRepo "github.com/todoapp/internal/task/repository"
	taskService "github.com/todoapp/internal/task/service"
	taskTransport "github.com/todoapp/internal/task/transport"

	userRepo "github.com/todoapp/internal/user/repository"
	userService "github.com/todoapp/internal/user/service"
	userTransport "github.com/todoapp/internal/user/transport"
)

type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
}

func NewServer(pool *pgxpool.Pool, addr string, logger *slog.Logger) *Server {
	// --- Repositories ---
	userRepository := userRepo.NewUserRepository(pool)
	taskRepository := taskRepo.NewTaskRepository(pool)
	statsRepository := statsRepo.NewStatisticsRepository(pool)

	// --- Services ---
	userSvc := userService.NewUserService(userRepository)
	taskSvc := taskService.NewTaskService(taskRepository)
	statsSvc := statsService.NewStatisticsService(statsRepository)

	// --- Handlers ---
	userHandler := userTransport.NewUserHandler(userSvc)
	taskHandler := taskTransport.NewTaskHandler(taskSvc)
	statsHandler := statsTransport.NewStatisticsHandler(statsSvc)

	// --- Router (Go 1.22+ enhanced patterns) ---
	mux := http.NewServeMux()

	// Users
	mux.HandleFunc("POST /api/v1/users", userHandler.CreateUser)
	mux.HandleFunc("GET /api/v1/users", userHandler.GetUsers)
	mux.HandleFunc("GET /api/v1/users/{id}", userHandler.GetUser)
	mux.HandleFunc("PATCH /api/v1/users/{id}", userHandler.PatchUser)
	mux.HandleFunc("DELETE /api/v1/users/{id}", userHandler.DeleteUser)

	// Tasks
	mux.HandleFunc("POST /api/v1/tasks", taskHandler.CreateTask)
	mux.HandleFunc("GET /api/v1/tasks", taskHandler.GetTasks)
	mux.HandleFunc("GET /api/v1/tasks/{id}", taskHandler.GetTask)
	mux.HandleFunc("PATCH /api/v1/tasks/{id}", taskHandler.PatchTask)
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", taskHandler.DeleteTask)

	// Tasks by user (spec: "Получить задачи конкретного пользователя")
	mux.HandleFunc("GET /api/v1/users/{user_id}/tasks", taskHandler.GetTasksByUser)

	// Statistics
	mux.HandleFunc("GET /api/v1/statistics", statsHandler.GetStatistics)

	// Profiling (pprof) — forward the entire /debug/pprof/ subtree to DefaultServeMux
	// where net/http/pprof registered its handlers via its init().
	mux.Handle("/debug/pprof/", http.DefaultServeMux)

	// Serve frontend static files
	frontendDir := "./frontend"
	if _, err := os.Stat(frontendDir); err == nil {
		mux.Handle("/", http.FileServer(http.Dir(frontendDir)))
	}

	// --- Middleware chain ---
	// ConcurrencyLimit returns both a middleware and the shared atomic counter.
	// The counter is passed to Logging so each log line records how many requests
	// were in-flight at the moment the response was sent.
	concLimit, activeCounter := middleware.ConcurrencyLimit(200)

	chain := middleware.Chain(
		middleware.Recover(logger),
		concLimit,
		middleware.RequestID(),
		middleware.Logging(logger, activeCounter),
		middleware.MaxBodySize(1<<20), // 1 MiB body limit
	)

	// --- CORS ---
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "X-Request-ID"},
		AllowCredentials: false,
	}).Handler(chain(mux))

	return &Server{
		httpServer: &http.Server{
			Addr:         addr,
			Handler:      corsHandler,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
		logger: logger,
	}
}

func (s *Server) Run() error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		s.logger.Info("starting server", "addr", s.httpServer.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	s.logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}

	s.logger.Info("server stopped gracefully")
	return nil
}
