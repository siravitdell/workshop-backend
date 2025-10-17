package router

import (
	"backend/interfaces/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// Router configuration
type Router struct {
	app             *fiber.App
	userHandler     *handler.UserHandler
	transferHandler *handler.TransferHandler
}

// NewRouter creates a new router
func NewRouter(userHandler *handler.UserHandler, transferHandler *handler.TransferHandler) *Router {
	app := fiber.New()

	// Add CORS middleware
	app.Use(cors.New())

	return &Router{
		app:             app,
		userHandler:     userHandler,
		transferHandler: transferHandler,
	}
}

// SetupRoutes configures all routes
func (r *Router) SetupRoutes() {
	// Basic route
	r.app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	// User routes
	userRoutes := r.app.Group("/users")
	userRoutes.Get("/", r.userHandler.GetAllUsers)
	userRoutes.Get("/:id", r.userHandler.GetUserByID)
	userRoutes.Post("/", r.userHandler.CreateUser)
	userRoutes.Put("/:id", r.userHandler.UpdateUser)
	userRoutes.Delete("/:id", r.userHandler.DeleteUser)

	// Transfer routes
	transferRoutes := r.app.Group("/transfers")
	transferRoutes.Post("/", r.transferHandler.CreateTransfer)
	transferRoutes.Get("/", r.transferHandler.GetTransfersByUserID)
	transferRoutes.Get("/:id", r.transferHandler.GetTransferByID)
}

// Start starts the server
func (r *Router) Start(port string) error {
	return r.app.Listen(":" + port)
}

// GetApp returns the fiber app instance
func (r *Router) GetApp() *fiber.App {
	return r.app
}
