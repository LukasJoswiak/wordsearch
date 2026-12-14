package app

import (
	"database/sql"
	"strings"

	"github.com/LukasJoswiak/wordsearch/models"
)

func (app *App) GetWords(puzzleID int) (*models.Words, error) {
	return app.Database.GetWords(puzzleID)
}

func (app *App) UpdateWords(url string, words models.WordsForm) error {
	puzzle, err := app.Database.GetPuzzle(url)
	if err != nil {
		return err
	}
	if puzzle == nil {
		return sql.ErrNoRows
	}

	var added, removed []string
	for _, word := range words.Words {
		value := strings.ToLower(strings.TrimSpace(word.Word))
		if value == strings.ToLower(strings.TrimSpace(word.ExistingWord)) {
			continue
		}
		if word.ExistingWord != "" {
			removed = append(removed, word.ExistingWord)
		}
		if value != "" {
			added = append(added, value)
		}
	}
	return app.Database.UpdateWords(puzzle.ID, removed, added)
}
