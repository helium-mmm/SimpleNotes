// internal/usecase/note_service.go
package usecase

import (
	"context"
	"errors"
	"math/rand"

	"github.com/helium-mmm/SimpleNotes/backend/internal/domain"
	"github.com/helium-mmm/SimpleNotes/backend/internal/repository"
)

type NoteService struct {
	repo *repository.MemoryNoteRepository
}

func NewNoteService(repo *repository.MemoryNoteRepository) *NoteService {
	return &NoteService{repo: repo}
}

func (s *NoteService) ListNotes(ctx context.Context) ([]*domain.Note, error) {
	return s.repo.GetAll(ctx)
}

func (s *NoteService) CreateNote(ctx context.Context, title, content string) (*domain.Note, error) {
	if title == "" {
		return nil, errors.New("title is required")
	}

	note := &domain.Note{
		ID:      generateID(),
		Title:   title,
		Content: content,
	}

	if err := s.repo.Create(ctx, note); err != nil {
		return nil, err
	}

	return note, nil
}

func (s *NoteService) DeleteNote(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

func generateID() string {
	var letters = []byte("abcdefghijklmnopqrstuvwxyz0123456789")
	id := make([]byte, 16)
	for i := 0; i < 16; i++ {
		id[i] = letters[rand.Intn(len(letters))]
	}
	return string(id)
}