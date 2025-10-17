package main

import (
	"backend/application/service"
	"backend/infrastructure/database"
	"backend/infrastructure/repository"
	"backend/interfaces/handler"
	"backend/interfaces/router"
	"log"
)

func main() {
	// Initialize database
	db := database.NewDatabase()
	defer db.Close()

	// Initialize repository (infrastructure layer)
	userRepo := repository.NewUserRepository(db.DB)
	transferRepo := repository.NewTransferRepository(db.DB)
	pointLedgerRepo := repository.NewPointLedgerRepository(db.DB)

	// Initialize service (application layer)
	userService := service.NewUserService(userRepo)
	transferService := service.NewTransferService(db.DB, transferRepo, pointLedgerRepo, userRepo)

	// Initialize handler (interface layer)
	userHandler := handler.NewUserHandler(userService)
	transferHandler := handler.NewTransferHandler(transferService)

	// Initialize router (interface layer)
	r := router.NewRouter(userHandler, transferHandler)
	r.SetupRoutes()

	// Start server
	log.Println("Starting server on :3000")
	if err := r.Start("3000"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
