package board

import (
	"strings"

	"github.com/WilliamsStudentsOnline/wso-go/services"
	"github.com/gin-gonic/gin"
)

type SearchBooksParams struct {
	Query string `form:"q" binding:"required"`
	Limit *int   `form:"limit"`
}

// SearchBooks godoc
// @Summary Search books to attach to an exchange
// @Description Title or ISBN. Saved books come first, then Google Books; Google lookups are rate limited per user
// @ID searchBoardBooks
// @Tags board
// @Produce json
// @Param q query string true "Title or ISBN"
// @Param limit query int false "Max results (default 8, max 20)"
// @Success 200 {array} models.Book
// @Security Bearer
// @Router /board/books [get]
func (t *Controller) SearchBooks(c *gin.Context) {
	var params SearchBooksParams
	if err := c.ShouldBindQuery(&params); err != nil {
		t.RespondBadBind(c, err)
		return
	}
	query := strings.TrimSpace(params.Query)
	limit := bookSearchDefaultLimit
	if params.Limit != nil && *params.Limit > 0 {
		limit = min(*params.Limit, bookSearchMaxLimit)
	}
	if len([]rune(query)) < 2 {
		t.RespondOK(c, []any{})
		return
	}
	found, err := t.searchBooks(c, services.GetUserID(c), query, limit)
	if err != nil {
		t.RespondError(c, err)
		return
	}
	t.RespondOK(c, found)
}
