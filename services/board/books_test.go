package board_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/WilliamsStudentsOnline/wso-go/lib"
	"github.com/WilliamsStudentsOnline/wso-go/lib/auth"
	"github.com/WilliamsStudentsOnline/wso-go/lib/redis_util"
	utils "github.com/WilliamsStudentsOnline/wso-go/lib/test_utils"
	"github.com/WilliamsStudentsOnline/wso-go/models"
	"github.com/WilliamsStudentsOnline/wso-go/services"
	. "github.com/WilliamsStudentsOnline/wso-go/services/board"
	"github.com/jinzhu/gorm"
	testify "github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
)

type doFunc func(method, path string, body any) (int, json.RawMessage, *services.RespError)

func setupBookBoard(t *testing.T, src BookSourceFunc) (*testify.Assertions, *gorm.DB, doFunc) {
	t.Helper()
	assert := testify.New(t)
	db := utils.SetupServiceTest(assert)
	router := utils.SetupRouter(auth.ScopeBulletin, auth.ScopeWriteSelf, auth.ScopeBulletinWrite, auth.ScopeUsers)
	cfg := utils.SetupConfig()
	cfg.RedisAddr = redis_util.TestRedisAddr()

	u := models.User{Type: models.UserTypeStudent, UnixID: "seller", Name: "Seller"}
	require.NoError(t, db.Create(&u).Error)
	utils.AddUserContexts(router, u.ID)
	// test Redis outlives the DB, so drop rate counts left by earlier runs
	now := time.Now()
	clearBookCache(t,
		redis_util.GetBoardBookRateKey(u.ID, "m"+now.Format("200601021504")),
		redis_util.GetBoardBookRateKey(u.ID, "d"+now.Format("20060102")))

	restore := UseBookSource(src)
	SetupRouter(router, db, cfg, zaptest.NewLogger(t).Sugar())
	restore()

	do := func(method, path string, body any) (int, json.RawMessage, *services.RespError) {
		var reader *bytes.Reader
		if body != nil {
			raw, _ := json.Marshal(body)
			reader = bytes.NewReader(raw)
		} else {
			reader = bytes.NewReader(nil)
		}
		w, err := utils.DoHTTPReq(router, method, path, reader)
		require.NoError(t, err)
		resp := utils.GetHTTPDataResp(assert, w.Body.Bytes())
		return w.Code, resp.Data, resp.Error
	}
	return assert, db, do
}

func clearBookCache(t *testing.T, keys ...string) {
	t.Helper()
	client, err := redis_util.SetupClient(redis_util.TestRedisAddr(), "", redis_util.BoardDatabaseID)
	require.NoError(t, err)
	require.NoError(t, client.Del(context.Background(), keys...))
}

func noGoogle(t *testing.T) BookSourceFunc {
	return func(context.Context, string, int) ([]*models.Book, error) {
		t.Error("unexpected Google Books call")
		return nil, nil
	}
}

func intent(s string) *string { return &s }

func TestBoard_Intent(t *testing.T) {
	assert, _, do := setupBookBoard(t, noGoogle(t))

	code, _, apiErr := do(http.MethodPost, "/threads", CreateThreadParams{
		Type: models.BoardThreadTypeExchange, Title: "Lamp", Body: "desk lamp",
	})
	assert.Equal(http.StatusBadRequest, code)
	require.NotNil(t, apiErr)
	assert.Equal(lib.ErrorBoardIntentRequired.Code, apiErr.ErrorCode)

	code, _, apiErr = do(http.MethodPost, "/threads", CreateThreadParams{
		Type: models.BoardThreadTypeDiscussion, Title: "Hi", Body: "hi", Intent: intent("selling"),
	})
	assert.Equal(http.StatusBadRequest, code)
	require.NotNil(t, apiErr)
	assert.Equal(lib.ErrorBoardIntentNotAllowed.Code, apiErr.ErrorCode)

	code, data, _ := do(http.MethodPost, "/threads", CreateThreadParams{
		Type: models.BoardThreadTypeExchange, Title: "Lamp", Body: "desk lamp", Intent: intent("selling"),
	})
	require.Equal(t, http.StatusCreated, code)
	var created models.BoardThread
	require.NoError(t, json.Unmarshal(data, &created))

	code, data, _ = do(http.MethodPatch, fmt.Sprintf("/threads/%d", created.ID), UpdateThreadParams{Intent: intent("trading")})
	require.Equal(t, http.StatusOK, code)
	var updated models.BoardThread
	require.NoError(t, json.Unmarshal(data, &updated))
	require.NotNil(t, updated.Intent)
	assert.Equal("trading", *updated.Intent)

	code, _, apiErr = do(http.MethodPost, "/threads", CreateThreadParams{
		Type: models.BoardThreadTypeLostAndFound, Title: "Keys", Body: "blue lanyard", Intent: intent("selling"),
	})
	assert.Equal(http.StatusBadRequest, code)
	require.NotNil(t, apiErr)
	assert.Equal(lib.ErrorBoardIntentRequired.Code, apiErr.ErrorCode)

	code, data, _ = do(http.MethodPost, "/threads", CreateThreadParams{
		Type: models.BoardThreadTypeLostAndFound, Title: "Keys", Body: "blue lanyard", Intent: intent("found"),
	})
	require.Equal(t, http.StatusCreated, code)
	require.NoError(t, json.Unmarshal(data, &created))
	require.NotNil(t, created.Intent)
	assert.Equal("found", *created.Intent)
}

func TestBoard_ExchangeBook(t *testing.T) {
	assert, db, do := setupBookBoard(t, noGoogle(t))
	book := models.Book{Title: "Introduction to Algorithms", Isbn: "9780262033848"}
	require.NoError(t, db.Create(&book).Error)

	code, _, apiErr := do(http.MethodPost, "/threads", CreateThreadParams{
		Type: models.BoardThreadTypeDiscussion, Title: "CLRS?", Body: "anyone",
		Book: &ThreadBookParams{Isbn: book.Isbn},
	})
	assert.Equal(http.StatusBadRequest, code)
	require.NotNil(t, apiErr)
	assert.Equal(lib.ErrorBoardBookNotAllowed.Code, apiErr.ErrorCode)

	// ISBN-10 of the same book
	code, data, _ := do(http.MethodPost, "/threads", CreateThreadParams{
		Type: models.BoardThreadTypeExchange, Title: "CLRS", Body: "barely used", Intent: intent("selling"),
		Book: &ThreadBookParams{Isbn: "0-262-03384-4", Condition: string(models.ConditionGood)},
	})
	require.Equal(t, http.StatusCreated, code)
	var created models.BoardThread
	require.NoError(t, json.Unmarshal(data, &created))
	require.NotNil(t, created.Book)
	require.NotNil(t, created.Book.Book)
	assert.Equal(book.ID, created.Book.BookID)
	assert.Equal(models.ConditionGood, created.Book.Condition)
	assert.Equal(book.Title, created.Book.Book.Title)

	var list []*models.BoardThread
	_, data, _ = do(http.MethodGet, fmt.Sprintf("/threads?bookID=%d", book.ID), nil)
	require.NoError(t, json.Unmarshal(data, &list))
	require.Len(t, list, 1)
	require.NotNil(t, list[0].Book)
	assert.Equal(book.Title, list[0].Book.Book.Title)

	code, data, _ = do(http.MethodPatch, fmt.Sprintf("/threads/%d", created.ID), UpdateThreadParams{RemoveBook: lib.TruePtr()})
	require.Equal(t, http.StatusOK, code)
	var updated models.BoardThread
	require.NoError(t, json.Unmarshal(data, &updated))
	assert.Nil(updated.Book)

	// re-attaching after removal must not trip the unique thread index
	code, _, _ = do(http.MethodPatch, fmt.Sprintf("/threads/%d", created.ID), UpdateThreadParams{
		Book: &ThreadBookParams{Isbn: book.Isbn},
	})
	assert.Equal(http.StatusOK, code)
}

func TestBoard_BookSearch(t *testing.T) {
	calls := 0
	src := func(_ context.Context, query string, _ int) ([]*models.Book, error) {
		calls++
		return []*models.Book{
			{Title: "Algorithms Unlocked", Isbn: "9780262518802"},
			{Title: "Introduction to Algorithms", Isbn: "9780262033848"},
		}, nil
	}
	assert, db, do := setupBookBoard(t, src)
	clearBookCache(t, redis_util.GetBoardBookQueryKey("algorithms", 8))
	saved := models.Book{Title: "Introduction to Algorithms", Isbn: "9780262033848"}
	require.NoError(t, db.Create(&saved).Error)

	var found []*models.Book
	code, data, _ := do(http.MethodGet, "/books?q=Algorithms", nil)
	require.Equal(t, http.StatusOK, code)
	require.NoError(t, json.Unmarshal(data, &found))
	require.Len(t, found, 2)
	// saved books first, Google duplicates dropped
	assert.Equal(saved.ID, found[0].ID)
	assert.Equal("9780262518802", found[1].Isbn)
	assert.Equal(1, calls)

	_, _, _ = do(http.MethodGet, "/books?q=algorithms", nil)
	assert.Equal(1, calls, "repeat query is served from cache")
}

func TestBoard_BookSearchRateLimit(t *testing.T) {
	calls := 0
	src := func(context.Context, string, int) ([]*models.Book, error) {
		calls++
		return []*models.Book{}, nil
	}
	assert, _, do := setupBookBoard(t, src)

	limited := false
	nonce := time.Now().UnixNano()
	for i := 0; i < 2*BookRatePerMinute+1 && !limited; i++ {
		code, _, apiErr := do(http.MethodGet, fmt.Sprintf("/books?q=zz%d-%d", nonce, i), nil)
		if code == http.StatusTooManyRequests {
			require.NotNil(t, apiErr)
			assert.Equal(lib.ErrorBoardBookSearchRateLimited.Code, apiErr.ErrorCode)
			limited = true
		}
	}
	assert.True(limited)
	assert.LessOrEqual(calls, 2*BookRatePerMinute)
}
