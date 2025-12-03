package api

import (
	"database/sql"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/kitos7/tg-backup/internal/config"
)

type ServerInput struct {
	Config *config.Config
	DB     *sql.DB
}

type Server struct {
	app    *fiber.App
	config *config.Config
	db     *sql.DB
}

func NewServer(input ServerInput) *Server {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})

	app.Use(recover.New())
	app.Use(logger.New())

	s := &Server{
		app:    app,
		config: input.Config,
		db:     input.DB,
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	s.app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := s.app.Group("/api")
	api.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "tg-backup API"})
	})
}

func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.config.HTTPPort)
	slog.Info("Starting HTTP server", "addr", addr)
	return s.app.Listen(addr)
}

func (s *Server) Shutdown() error {
	return s.app.Shutdown()
}
