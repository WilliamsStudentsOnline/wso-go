package board

import (
	"context"

	"github.com/WilliamsStudentsOnline/wso-go/models"
)

type BookSourceFunc func(ctx context.Context, query string, limit int) ([]*models.Book, error)

func (f BookSourceFunc) Search(ctx context.Context, query string, limit int) ([]*models.Book, error) {
	return f(ctx, query, limit)
}

// UseBookSource replaces Google Books for controllers built until restore is called
func UseBookSource(f BookSourceFunc) (restore func()) {
	prev := newBookSource
	newBookSource = func(string) (bookSource, error) { return f, nil }
	return func() { newBookSource = prev }
}

const BookRatePerMinute = bookRatePerMinute
