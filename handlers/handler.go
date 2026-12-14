package handlers

import (
    "log"
    "net/http"

    "github.com/gorilla/mux"

    "github.com/LukasJoswiak/wordsearch/app"
    "github.com/LukasJoswiak/wordsearch/assets"
)

type Error interface {
    error
    Status() int
}

type StatusError struct {
    Code int
    Err error
}

type Handler struct {
    Handle func(w http.ResponseWriter, r *http.Request) error
}

type Environment struct {
    app *app.App
}

func New(app *app.App) *Environment {
    env := &Environment{app: app}
    return env
}

func (env *Environment) Init(r *mux.Router) {
    files := http.FileServerFS(assets.Files)
    r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", files)).Methods("GET")
    r.Handle("/favicon.ico", files)

    r.Handle("/", Handler{env.homeHandler}).Methods("GET")
    r.Handle("/p/{url:[0-9]+}", Handler{env.solvePuzzleHandler}).Methods("GET")
    r.Handle("/p/{url:[0-9]+}/edit", Handler{env.editPuzzleHandler}).Methods("GET")
    r.Handle("/v/{url:[0-9]+}", Handler{env.viewPuzzleHandler})

    s := r.PathPrefix("/puzzle").Subrouter()
    s.Handle("/create", Handler{env.createPuzzleHandler}).Methods("POST");
    s.Handle("/{url:[0-9]+}/update", Handler{env.updatePuzzleHandler}).Methods("POST")
    s.Handle("/{view_url:[0-9]+}/clone", Handler{env.clonePuzzleHandler}).Methods("POST")

    s.Handle("/{url:[0-9]+}/words", Handler{env.wordsHandler}).Methods("POST")

    r.PathPrefix("/").Handler(Handler{env.catchAllHandler})
}

func (se StatusError) Error() string {
    if se.Err != nil {
        return se.Err.Error()
    }
    return ""
}

func (se StatusError) Status() int {
    return se.Code
}

func (handler Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    err := handler.Handle(w, r)
    if err != nil {
        switch e := err.(type) {
        case Error:
            if e.Status() >= http.StatusInternalServerError {
                log.Printf("HTTP %d: %v", e.Status(), e)
            }
            errorHandler(w, r, e.Status())
        default:
            log.Printf("HTTP 500: %v", err)
            http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
        }
    }
}
