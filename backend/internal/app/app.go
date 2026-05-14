package app

import (
	"context"
	"net/http"

	apphttp "github.com/helium-mmm/SimpleNotes/backend/internal/adapter/http"
	"github.com/helium-mmm/SimpleNotes/backend/internal/repository"
	"github.com/helium-mmm/SimpleNotes/backend/internal/usecase"
)

type App struct {
	Handler *apphttp.NoteHandler
}

func NewApp() *App {
	repo := repository.NewMemoryNoteRepository()
	service := usecase.NewNoteService(repo)
	handler := apphttp.NewNoteHandler(service)

	return &App{Handler: handler}
}

func (a *App) Run(ctx context.Context, port string) error {
	mux := http.NewServeMux()

	// Registered routes
	mux.HandleFunc("GET /notes", a.Handler.ListNotesHandler)
	mux.HandleFunc("POST /notes", a.Handler.CreateNoteHandler)
	mux.HandleFunc("DELETE /notes/{id}", a.Handler.DeleteNoteHandler)

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		srv.Close()
	}()

	return srv.ListenAndServe()
}
