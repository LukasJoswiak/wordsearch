package db_test

import (
	"path/filepath"
	"testing"

	"github.com/LukasJoswiak/wordsearch/app"
	"github.com/LukasJoswiak/wordsearch/db"
	"github.com/LukasJoswiak/wordsearch/models"
)

func openDB(t *testing.T, path string) *db.Database {
	t.Helper()
	database, err := db.InitDB(&db.Config{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func TestPuzzlePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "word search.db")
	database := openDB(t, path)
	if got, err := database.GetPuzzle("123"); got != nil || err != nil {
		t.Fatalf("missing puzzle: %v, %v", got, err)
	}
	p := &models.Puzzle{URL: "123", ViewURL: "456", Data: "abc,def"}
	if err := database.CreatePuzzle(p); err != nil {
		t.Fatal(err)
	}
	if err := database.CreatePuzzle(p); err == nil {
		t.Fatal("duplicate puzzle accepted")
	}
	got, err := database.GetPuzzle(p.URL)
	if err != nil || got == nil || got.ViewURL != p.ViewURL || got.Data != p.Data {
		t.Fatalf("edit lookup: %v, %v", got, err)
	}
	got.Data = "ghi,jkl"
	if err := database.UpdatePuzzle(got); err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	view, err := openDB(t, path).GetPuzzleByViewUrl(p.ViewURL)
	if err != nil || view == nil || view.ID != got.ID || view.Data != got.Data || view.URL != "" {
		t.Fatalf("view lookup after reopen: %v, %v", view, err)
	}
}

func TestWordEdits(t *testing.T) {
	database := openDB(t, filepath.Join(t.TempDir(), "test.db"))
	a := &app.App{Database: database}
	for _, url := range []string{"1", "2"} {
		if err := database.CreatePuzzle(&models.Puzzle{URL: url, ViewURL: url + "0", Data: "café"}); err != nil {
			t.Fatal(err)
		}
		if err := a.UpdateWords(url, models.WordsForm{Words: []models.WordInput{
			{Word: " CAFÉ "}, {Word: "café"}, {Word: "bye"},
		}}); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.UpdateWords("1", models.WordsForm{Words: []models.WordInput{
		{ExistingWord: "café", Word: "cafe"}, {ExistingWord: "bye"},
	}}); err != nil {
		t.Fatal(err)
	}
	for url, want := range map[string][]string{"1": {"cafe"}, "2": {"bye", "café"}} {
		p, err := database.GetPuzzle(url)
		if err != nil || p == nil {
			t.Fatalf("lookup: %v, %v", p, err)
		}
		got, err := database.GetWords(p.ID)
		if err != nil || len(got.Words) != len(want) {
			t.Fatalf("words for %s: %v, %v", url, got, err)
		}
		for i, word := range want {
			if got.Words[i].Word != word {
				t.Fatalf("expected %s, got %s", word, got.Words[i].Word)
			}
		}
	}
	if err := database.UpdateWords(999, nil, []string{"missing"}); err == nil {
		t.Fatal("expected a foreign key error")
	}
}
