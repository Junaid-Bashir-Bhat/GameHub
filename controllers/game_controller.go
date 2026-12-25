package controllers

import (
	"encoding/json"
	"net/http"

	"gamehub/services"
)

type GameController struct {
	GameService *services.GameService
}

// Constructor
func NewGameController(gameService *services.GameService) *GameController {
	return &GameController{
		GameService: gameService,
	}
}

// Get all games
func (c *GameController) GetAllGames(w http.ResponseWriter, r *http.Request) {

	games, err := c.GameService.GetAllGames()

	if err != nil {
		http.Error(w, "Failed to fetch games", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(games)
}
