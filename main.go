package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"

	"gamehub/controllers"
	"gamehub/database"
	"gamehub/repositories"
	"gamehub/services"
)

func main() {

	// Load environment variables
	// Load environment variables from .env if available
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Connect to database
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Create Repository
	gameRepo := repositories.NewGameRepository(db)

	// Create Service
	gameService := services.NewGameService(gameRepo)

	// Create Controller
	gameController := controllers.NewGameController(gameService)

	// Register Routes
	http.HandleFunc("/games", gameController.GetAllGames)

	// Start HTTP Server
	log.Println("GameHub server running on port 8080")

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Println(err)
	}
}
