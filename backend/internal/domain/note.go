package domain

import (
	"time"
	"errors"
)

var ErrNoteNotFound = errors.New("note not found")


type Note struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}
