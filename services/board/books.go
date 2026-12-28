package board

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/WilliamsStudentsOnline/wso-go/lib"
	"github.com/WilliamsStudentsOnline/wso-go/lib/isbn"
	"github.com/WilliamsStudentsOnline/wso-go/lib/redis_util"
	"github.com/WilliamsStudentsOnline/wso-go/models"
	books "google.golang.org/api/books/v1"
	"google.golang.org/api/option"
)

const (
	bookSearchDefaultLimit = 8
	bookSearchMaxLimit     = 20
	bookCacheTTL           = 24 * time.Hour

	// Google lookups per user; cached and local results are free
	bookRatePerMinute = 20
	bookRatePerDay    = 300
)

type bookSource interface {
	Search(ctx context.Context, query string, limit int) ([]*models.Book, error)
}

// swapped in tests
var newBookSource = func(apiKey string) (bookSource, error) {
	return newGoogleBooks(apiKey)
}

type googleBooks struct {
	volumes *books.VolumesService
}

func newGoogleBooks(apiKey string) (*googleBooks, error) {
	opt := option.WithoutAuthentication()
	if apiKey != "" {
		opt = option.WithAPIKey(apiKey)
	}
	svc, err := books.NewService(context.Background(), opt)
	if err != nil {
		return nil, err
	}
	return &googleBooks{volumes: books.NewVolumesService(svc)}, nil
}

func (g *googleBooks) Search(ctx context.Context, query string, limit int) ([]*models.Book, error) {
	res, err := g.volumes.List(query).
		Context(ctx).
		MaxResults(int64(limit)).
		PrintType("books").
		Fields("items/volumeInfo/authors",
			"items/volumeInfo/imageLinks/thumbnail",
			"items/volumeInfo/industryIdentifiers",
			"items/volumeInfo/infoLink",
			"items/volumeInfo/publisher",
			"items/volumeInfo/subtitle",
			"items/volumeInfo/title").
		Do()
	if err != nil {
		return nil, err
	}
	out := make([]*models.Book, 0, len(res.Items))
	for _, v := range res.Items {
		if b := volumeToBook(v); b != nil {
			out = append(out, b)
		}
	}
	return out, nil
}

// nil for volumes without an ISBN, which we cannot attach
func volumeToBook(v *books.Volume) *models.Book {
	if v == nil || v.VolumeInfo == nil {
		return nil
	}
	info := v.VolumeInfo
	isbn10, isbn13 := "", ""
	for _, id := range info.IndustryIdentifiers {
		switch id.Type {
		case "ISBN_10":
			isbn10 = id.Identifier
		case "ISBN_13":
			isbn13 = id.Identifier
		}
	}
	if isbn13 == "" && isbn10 != "" {
		isbn13 = isbn.ConvertIsbn10to13(isbn10)
	}
	if isbn13 == "" || info.Title == "" {
		return nil
	}
	b := &models.Book{
		Title:     info.Title,
		Authors:   info.Authors,
		Isbn:      isbn13,
		Subtitle:  nonEmpty(info.Subtitle),
		Publisher: nonEmpty(info.Publisher),
		InfoLink:  nonEmpty(info.InfoLink),
	}
	if info.ImageLinks != nil && info.ImageLinks.Thumbnail != "" {
		// Google serves http thumbnails; the curl edge is decorative
		thumb := strings.Replace(info.ImageLinks.Thumbnail, "http://", "https://", 1)
		thumb = strings.Replace(thumb, "&edge=curl", "", 1)
		b.ImageLink = &thumb
	}
	return b
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// normalizeISBN returns an ISBN-13 for ISBN-10/13 input, or ""
func normalizeISBN(raw string) string {
	s := strings.ToUpper(isbn.CleanISBN(strings.TrimSpace(raw)))
	if len(s) == 10 {
		for i, c := range s {
			if (c < '0' || c > '9') && !(i == 9 && c == 'X') {
				return ""
			}
		}
		return isbn.ConvertIsbn10to13(s)
	}
	if len(s) != 13 {
		return ""
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return ""
		}
	}
	return s
}

// allowGoogle counts one Google lookup against the user's limits
func (t *Controller) allowGoogle(ctx context.Context, userID uint) (bool, error) {
	client := t.cache.Client()
	if client == nil {
		return true, nil
	}
	now := time.Now()
	minute, err := client.IncrWithExpiration(ctx,
		redis_util.GetBoardBookRateKey(userID, "m"+now.Format("200601021504")), time.Minute)
	if err != nil {
		return true, err
	}
	day, err := client.IncrWithExpiration(ctx,
		redis_util.GetBoardBookRateKey(userID, "d"+now.Format("20060102")), 24*time.Hour)
	if err != nil {
		return true, err
	}
	return minute <= bookRatePerMinute && day <= bookRatePerDay, nil
}

func (t *Controller) cacheGetBooks(ctx context.Context, key string) ([]*models.Book, bool) {
	raw, err := t.cache.Client().Get(ctx, key)
	if err != nil {
		return nil, false
	}
	s, ok := raw.(string)
	if !ok {
		return nil, false
	}
	var out []*models.Book
	if json.Unmarshal([]byte(s), &out) != nil {
		return nil, false
	}
	return out, true
}

func (t *Controller) cacheSetBooks(ctx context.Context, key string, list []*models.Book) {
	payload, err := json.Marshal(list)
	if err != nil {
		return
	}
	_ = t.cache.Client().SetWithExpiration(ctx, key, payload, bookCacheTTL)
}

// googleSearch serves from cache, else spends one of the user's lookups
func (t *Controller) googleSearch(ctx context.Context, userID uint, query string, limit int) ([]*models.Book, error) {
	key := redis_util.GetBoardBookQueryKey(strings.ToLower(query), limit)
	if cached, ok := t.cacheGetBooks(ctx, key); ok {
		return cached, nil
	}
	allowed, err := t.allowGoogle(ctx, userID)
	if err != nil {
		t.Log.Warnw("book search rate limit unavailable", "err", err)
	}
	if !allowed {
		return nil, lib.ErrorBoardBookSearchRateLimited
	}
	if t.books == nil {
		return nil, lib.ErrorBoardBookSearchUnavailable
	}
	found, err := t.books.Search(ctx, query, limit)
	if err != nil {
		t.Log.Warnw("google books search failed", "err", err)
		return nil, lib.ErrorBoardBookSearchUnavailable
	}
	t.cacheSetBooks(ctx, key, found)
	for _, b := range found {
		t.cacheSetBooks(ctx, redis_util.GetBoardBookISBNKey(b.Isbn), []*models.Book{b})
	}
	return found, nil
}

func (t *Controller) searchBooks(ctx context.Context, userID uint, query string, limit int) ([]*models.Book, error) {
	if code := normalizeISBN(query); code != "" {
		b, err := t.lookupISBN(ctx, userID, code)
		if err != nil {
			if err == lib.ErrorBoardBookNotFound {
				return []*models.Book{}, nil
			}
			return nil, err
		}
		return []*models.Book{b}, nil
	}

	local := make([]*models.Book, 0, limit)
	like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(query) + "%"
	if err := t.bookModel.DB.Where("title LIKE ?", like).Order("title").Limit(limit).Find(&local).Error; err != nil {
		return nil, err
	}
	if len(local) >= limit {
		return local, nil
	}

	remote, err := t.googleSearch(ctx, userID, query, limit)
	if err != nil {
		if len(local) > 0 {
			return local, nil
		}
		return nil, err
	}
	seen := make(map[string]bool, len(local))
	for _, b := range local {
		seen[b.Isbn] = true
	}
	for _, b := range remote {
		if len(local) >= limit {
			break
		}
		if !seen[b.Isbn] {
			seen[b.Isbn] = true
			local = append(local, b)
		}
	}
	return local, nil
}

// lookupISBN finds a book locally, in cache, or on Google, without saving it
func (t *Controller) lookupISBN(ctx context.Context, userID uint, code string) (*models.Book, error) {
	var b models.Book
	err := t.bookModel.DB.Where("isbn = ?", code).First(&b).Error
	if err == nil {
		return &b, nil
	}
	if cached, ok := t.cacheGetBooks(ctx, redis_util.GetBoardBookISBNKey(code)); ok && len(cached) > 0 {
		return cached[0], nil
	}
	found, err := t.googleSearch(ctx, userID, "isbn:"+code, 5)
	if err != nil {
		return nil, err
	}
	for _, f := range found {
		if f.Isbn == code {
			return f, nil
		}
	}
	return nil, lib.ErrorBoardBookNotFound
}

type ThreadBookParams struct {
	Isbn      string `json:"isbn" binding:"required"`
	Condition string `json:"condition" enums:",POOR,FAIR,GOOD,VERY_GOOD,LIKE_NEW,NEW"`
}

// resolveThreadBook saves the looked-up book and builds the attachment
func (t *Controller) resolveThreadBook(ctx context.Context, userID uint, p *ThreadBookParams) (*models.BoardThreadBook, error) {
	code := normalizeISBN(p.Isbn)
	cond := models.Condition(p.Condition)
	if code == "" || !models.IsValidBookCondition(cond) {
		return nil, lib.ErrorBoardInvalidBook
	}
	b, err := t.lookupISBN(ctx, userID, code)
	if err != nil {
		return nil, err
	}
	if b.ID == 0 {
		if err := t.bookModel.CreateBook(b); err != nil {
			return nil, err
		}
	}
	return &models.BoardThreadBook{BookID: b.ID, Book: b, Condition: cond}, nil
}
