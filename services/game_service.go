package services

import (
	"gamehub/models"
	"gamehub/repositories"
)

type GameService struct {
	GameRepo *repositories.GameRepository
}

func NewGameService(repo *repositories.GameRepository) *GameService {
	return &GameService{
		GameRepo: repo,
	}
}

func (s *GameService) GetAllGames() ([]models.Game, error) {
	return s.GameRepo.GetAllGames()
}
