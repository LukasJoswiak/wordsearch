package db

import "github.com/LukasJoswiak/wordsearch/models"

func (db *Database) GetWords(puzzleID int) (*models.Words, error) {
	const selectWords = `
		SELECT w.word
		FROM words w
		JOIN puzzle_words pw ON pw.word_id = w.id
		WHERE pw.puzzle_id = ?
		ORDER BY w.word
	`

	rows, err := db.db.Query(selectWords, puzzleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	words := &models.Words{PuzzleID: puzzleID}
	for rows.Next() {
		var word models.Word
		if err := rows.Scan(&word.Word); err != nil {
			return nil, err
		}
		words.Words = append(words.Words, word)
	}
	return words, rows.Err()
}

// Applies a form submission atomically, leaving shared words intact.
func (db *Database) UpdateWords(puzzleID int, removed, added []string) error {
	const deletePuzzleWord = `
		DELETE FROM puzzle_words
		WHERE puzzle_id = ?
		  AND word_id = (SELECT id FROM words WHERE word = ?)
	`
	const insertWord = `
		INSERT INTO words (word)
		VALUES (?)
		ON CONFLICT(word) DO NOTHING
	`
	const insertPuzzleWord = `
		INSERT INTO puzzle_words (word_id, puzzle_id)
		SELECT id, ? FROM words WHERE word = ?
		ON CONFLICT(word_id, puzzle_id) DO NOTHING
	`

	tx, err := db.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, word := range removed {
		if _, err := tx.Exec(deletePuzzleWord, puzzleID, word); err != nil {
			return err
		}
	}

	for _, word := range added {
		if _, err := tx.Exec(insertWord, word); err != nil {
			return err
		}

		if _, err := tx.Exec(insertPuzzleWord, puzzleID, word); err != nil {
			return err
		}
	}
	return tx.Commit()
}
