package app

import "github.com/LukasJoswiak/wordsearch/db"

type App struct {
	Database *db.Database
}

func New(dbPath string) (*App, error) {
	database, err := db.InitDB(dbPath)
	if err != nil {
		return nil, err
	}
	return &App{Database: database}, nil
}

func (app *App) Close() error {
	return app.Database.Close()
}
