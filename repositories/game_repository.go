package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"gamehub/models"
)

type GameRepository struct {
	DB *pgxpool.Pool
}

func NewGameRepository(db *pgxpool.Pool) *GameRepository {
	return &GameRepository{
		DB: db,
	}
}

func (r *GameRepository) GetAllGames() ([]models.Game, error) {

	query := `
        SELECT id, title, genre, platform, release_year, created_at
        FROM games
        ORDER BY id
    `

	rows, err := r.DB.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var games []models.Game

	for rows.Next() {
		var game models.Game

		err := rows.Scan(
			&game.ID,
			&game.Title,
			&game.Genre,
			&game.Platform,
			&game.ReleaseYear,
			&game.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		games = append(games, game)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return games, nil
}
