package db

import (
	"database/sql"

	"github.com/LukasJoswiak/wordsearch/models"
)

func (db *Database) GetPuzzle(url string) (*models.Puzzle, error) {
	puzzle := &models.Puzzle{URL: url}
	err := db.db.QueryRow(`SELECT id, view_url, data FROM puzzles WHERE url = ?`, url).
		Scan(&puzzle.ID, &puzzle.ViewURL, &puzzle.Data)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return puzzle, nil
}

func (db *Database) GetPuzzleByViewUrl(url string) (*models.Puzzle, error) {
	puzzle := &models.Puzzle{ViewURL: url}
	err := db.db.QueryRow(`SELECT id, data FROM puzzles WHERE view_url = ?`, url).
		Scan(&puzzle.ID, &puzzle.Data)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return puzzle, nil
}

func (db *Database) CreatePuzzle(puzzle *models.Puzzle) error {
	_, err := db.db.Exec(`INSERT INTO puzzles (url, view_url, data, type, datetime)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)`, puzzle.URL, puzzle.ViewURL, puzzle.Data, puzzle.Type)
	return err
}

func (db *Database) UpdatePuzzle(puzzle *models.Puzzle) error {
	_, err := db.db.Exec(`UPDATE puzzles SET data = ? WHERE id = ?`, puzzle.Data, puzzle.ID)
	return err
}
