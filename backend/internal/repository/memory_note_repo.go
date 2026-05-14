// internal/repository/memory_note_repo.go
package repository

import (
	"context"
	"sync"
	"time"

	"github.com/helium-mmm/SimpleNotes/backend/internal/domain"
)


type MemoryNoteRepository struct {
	data map[string]*domain.Note
	mu   sync.RWMutex
}

func NewMemoryNoteRepository() *MemoryNoteRepository {
	return &MemoryNoteRepository{
		data: make(map[string]*domain.Note),
	}
}

func (r *MemoryNoteRepository) GetAll(ctx context.Context) ([]*domain.Note, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	notes := make([]*domain.Note, 0, len(r.data))
	for _, note := range r.data {
		notes = append(notes, note)
	}

	return notes, nil
}

func (r *MemoryNoteRepository) Create(ctx context.Context, note *domain.Note) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	note.CreatedAt = time.Now()
	r.data[note.ID] = note

	return nil
}

func (r *MemoryNoteRepository) Delete(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.data[id]; !exists {
		return domain.ErrNoteNotFound
	}

	delete(r.data, id)
	return nil
}