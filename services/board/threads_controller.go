package board

import (
	"net/http"
	"time"

	"github.com/WilliamsStudentsOnline/wso-go/lib"
	"github.com/WilliamsStudentsOnline/wso-go/models"
	"github.com/WilliamsStudentsOnline/wso-go/services"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
)

// ListThreads godoc
// @Summary List board threads
// @ID listBoardThreads
// @Tags board
// @Produce json
// @Param cursor query string false "Cursor pagination"
// @Param offset query int false "Offset pagination"
// @Param limit query int false "Limit"
// @Param sort query string false "activity|created|startsAt"
// @Param includeNull query bool false "Include null startsAt when sorting by startsAt"
// @Param type[] query []string false "Thread types"
// @Param resolved query bool false "Filter by resolved"
// @Param offeringRide query bool false "Filter rides by offeringRide"
// @Param userID query int false "Filter by author"
// @Param bookID query int false "Filter exchanges by attached book"
// @Success 200 {array} models.BoardThread
// @Security Bearer
// @Router /board/threads [get]
func (t *Controller) ListThreads(c *gin.Context) {
	params := models.GetBoardThreadsOptions{}
	if err := c.ShouldBindQuery(&params); err != nil {
		t.RespondBadBind(c, err)
		return
	}

	var threads []*models.BoardThread
	if err := t.threadModel.GetThreads(&threads, &params); err != nil {
		t.RespondError(c, err)
		return
	}

	count, err := t.threadModel.CountThreads(&params)
	if err != nil {
		t.RespondError(c, err)
		return
	}
	t.SetPaginationTotal(c, count)

	sanitizeThreads(c, threads)

	limit := 50
	if params.Limit != nil {
		limit = int(*params.Limit)
	}
	// Only emit a next cursor when this page was full — otherwise clients
	// walk onto an empty trailing page.
	if len(threads) == limit {
		sort := params.Sort
		if sort == "" {
			sort = "activity"
		}
		t.SetNextCursor(c, models.BoardCursorForThread(threads[len(threads)-1], sort))
	}

	t.RespondOK(c, threads)
}

// GetThread godoc
// @Summary Get board thread
// @ID getBoardThread
// @Tags board
// @Produce json
// @Param threadID path uint true "Thread ID"
// @Success 200 {object} models.BoardThread
// @Security Bearer
// @Router /board/threads/{threadID} [get]
func (t *Controller) GetThread(c *gin.Context) {
	threadID, err := services.GetUIntParam(c, "threadID")
	if err != nil {
		t.RespondErrorCode(c, http.StatusBadRequest, err)
		return
	}

	params := models.GetBoardThreadByIDOptions{}
	_ = c.ShouldBindQuery(&params)

	var thread models.BoardThread
	if err := t.threadModel.GetThreadByID(threadID, &thread, &params); err != nil {
		t.RespondError(c, err)
		return
	}

	if err := t.fillPollResults(c, thread.Poll); err != nil {
		t.RespondError(c, err)
		return
	}

	sanitizeThread(c, &thread)
	t.RespondOK(c, thread)
}

type createThreadRideParams struct {
	OfferingRide *bool  `json:"offeringRide"`
	Source       string `json:"source"`
	Destination  string `json:"destination"`
}

type CreateThreadParams struct {
	Type           string                  `json:"type" binding:"required"`
	Title          string                  `json:"title" binding:"required"`
	Body           string                  `json:"body" binding:"required"`
	RepliesEnabled *bool                   `json:"repliesEnabled"`
	Resolved       *bool                   `json:"resolved"`
	StartsAt       *time.Time              `json:"startsAt"`
	EndsAt         *time.Time              `json:"endsAt"`
	Ride           *createThreadRideParams `json:"ride"`
	Poll           *createThreadPollParams `json:"poll"`
	// Required for exchanges
	Intent *string           `json:"intent" enums:"selling,looking,trading,lost,found"`
	Book   *ThreadBookParams `json:"book"`
}

// CreateThread godoc
// @Summary Create board thread
// @ID createBoardThread
// @Tags board
// @Accept json
// @Produce json
// @Param body body CreateThreadParams true "Create params"
// @Success 201 {object} models.BoardThread
// @Security Bearer
// @Router /board/threads [post]
func (t *Controller) CreateThread(c *gin.Context) {
	userID := services.GetUserID(c)

	var params CreateThreadParams
	if err := c.ShouldBind(&params); err != nil {
		t.RespondBadBind(c, err)
		return
	}

	if !models.IsValidBoardThreadType(params.Type) {
		t.RespondAPIError(c, lib.ErrorBoardInvalidType)
		return
	}

	if params.StartsAt != nil && params.EndsAt != nil && params.StartsAt.After(*params.EndsAt) {
		t.RespondAPIError(c, lib.ErrorBoardInvalidDates)
		return
	}

	var poll *models.BoardPoll
	if params.Poll != nil {
		if params.Type != models.BoardThreadTypeDiscussion {
			t.RespondAPIError(c, lib.ErrorBoardPollNotAllowed)
			return
		}
		var ok bool
		if poll, ok = newPoll(params.Poll); !ok {
			t.RespondAPIError(c, lib.ErrorBoardInvalidPoll)
			return
		}
	}

	isExchange := params.Type == models.BoardThreadTypeExchange
	if models.BoardTypeHasIntent(params.Type) {
		if params.Intent == nil || !models.IsValidBoardIntent(params.Type, *params.Intent) {
			t.RespondAPIError(c, lib.ErrorBoardIntentRequired)
			return
		}
	} else if params.Intent != nil {
		t.RespondAPIError(c, lib.ErrorBoardIntentNotAllowed)
		return
	}

	var book *models.BoardThreadBook
	if params.Book != nil {
		if !isExchange {
			t.RespondAPIError(c, lib.ErrorBoardBookNotAllowed)
			return
		}
		var err error
		if book, err = t.resolveThreadBook(c, userID, params.Book); err != nil {
			t.RespondError(c, err)
			return
		}
	}

	user := new(models.User)
	if err := t.userModel.GetUserByID(userID, user); err != nil {
		if gorm.IsRecordNotFoundError(err) {
			c.Set(services.UpdateTokenKey, true)
			err = lib.ErrorAuthedUserNotFound
		}
		t.RespondError(c, err)
		return
	}

	repliesEnabled := lib.TruePtr()
	if params.RepliesEnabled != nil {
		repliesEnabled = params.RepliesEnabled
	}

	thread := &models.BoardThread{
		Type:           params.Type,
		Title:          params.Title,
		UserID:         userID,
		ExUserName:     user.Name,
		RepliesEnabled: repliesEnabled,
		Resolved:       params.Resolved,
		StartsAt:       params.StartsAt,
		EndsAt:         params.EndsAt,
		Intent:         params.Intent,
		LastActive:     time.Now(),
	}

	var ride *models.BoardRideInformation
	if params.Type == models.BoardThreadTypeRide {
		if params.Ride == nil || params.Ride.OfferingRide == nil ||
			params.Ride.Source == "" || params.Ride.Destination == "" {
			t.RespondAPIError(c, lib.ErrorBoardRideInformationRequired)
			return
		}
		ride = &models.BoardRideInformation{
			OfferingRide: params.Ride.OfferingRide,
			Source:       params.Ride.Source,
			Destination:  params.Ride.Destination,
		}
	}

	if err := t.threadModel.CreateThread(thread, params.Body, ride, poll, book); err != nil {
		t.RespondError(c, err)
		return
	}

	t.RespondCreated(c, thread)
}

type UpdateThreadParams struct {
	Title          *string                 `json:"title"`
	Body           *string                 `json:"body"`
	RepliesEnabled *bool                   `json:"repliesEnabled"`
	Resolved       *bool                   `json:"resolved"`
	StartsAt       *time.Time              `json:"startsAt"`
	EndsAt         *time.Time              `json:"endsAt"`
	Type           *string                 `json:"type"`
	Ride           *createThreadRideParams `json:"ride"`
	Intent         *string                 `json:"intent" enums:"selling,looking,trading,lost,found"`
	Book           *ThreadBookParams       `json:"book"`
	RemoveBook     *bool                   `json:"removeBook"`
}

// UpdateThread godoc
// @Summary Update board thread
// @ID updateBoardThread
// @Tags board
// @Accept json
// @Produce json
// @Param threadID path uint true "Thread ID"
// @Param body body UpdateThreadParams true "Update params"
// @Success 200 {object} models.BoardThread
// @Security Bearer
// @Router /board/threads/{threadID} [patch]
func (t *Controller) UpdateThread(c *gin.Context) {
	userID := services.GetUserID(c)

	threadID, err := services.GetUIntParam(c, "threadID")
	if err != nil {
		t.RespondErrorCode(c, http.StatusBadRequest, err)
		return
	}

	var params UpdateThreadParams
	if err := c.ShouldBind(&params); err != nil {
		t.RespondBadBind(c, err)
		return
	}

	if params.Type != nil {
		t.RespondAPIError(c, lib.ErrorBoardTypeImmutable)
		return
	}

	var thread models.BoardThread
	if err := t.threadModel.GetThreadByID(threadID, &thread, &models.GetBoardThreadByIDOptions{
		Preload: []string{"user", "ride", "posts", "book"},
	}); err != nil {
		t.RespondError(c, err)
		return
	}

	if !canMutate(c, thread.UserID) {
		t.RespondError(c, lib.ErrorMustBeSelf)
		return
	}

	if params.Title != nil {
		thread.Title = *params.Title
	}
	if params.RepliesEnabled != nil {
		thread.RepliesEnabled = params.RepliesEnabled
	}
	if params.Resolved != nil {
		thread.Resolved = params.Resolved
	}
	if params.StartsAt != nil {
		thread.StartsAt = params.StartsAt
	}
	if params.EndsAt != nil {
		thread.EndsAt = params.EndsAt
	}
	if thread.StartsAt != nil && thread.EndsAt != nil && thread.StartsAt.After(*thread.EndsAt) {
		t.RespondAPIError(c, lib.ErrorBoardInvalidDates)
		return
	}

	isExchange := thread.Type == models.BoardThreadTypeExchange
	if params.Intent != nil {
		if !models.BoardTypeHasIntent(thread.Type) {
			t.RespondAPIError(c, lib.ErrorBoardIntentNotAllowed)
			return
		}
		if !models.IsValidBoardIntent(thread.Type, *params.Intent) {
			t.RespondAPIError(c, lib.ErrorBoardIntentRequired)
			return
		}
		thread.Intent = params.Intent
	}

	bookChanged := false
	var book *models.BoardThreadBook
	if params.Book != nil || (params.RemoveBook != nil && *params.RemoveBook) {
		if !isExchange {
			t.RespondAPIError(c, lib.ErrorBoardBookNotAllowed)
			return
		}
		bookChanged = true
		if params.Book != nil {
			var err error
			if book, err = t.resolveThreadBook(c, userID, params.Book); err != nil {
				t.RespondError(c, err)
				return
			}
		}
	}

	if err := t.threadModel.UpdateThread(&thread); err != nil {
		t.RespondError(c, err)
		return
	}

	if params.Body != nil {
		if err := t.threadModel.UpdateOPContent(thread.ID, *params.Body); err != nil {
			t.RespondError(c, err)
			return
		}
		thread.Body = *params.Body
	}

	if params.Ride != nil && thread.Type == models.BoardThreadTypeRide {
		if thread.RideInformation == nil {
			thread.RideInformation = &models.BoardRideInformation{ThreadID: thread.ID}
		}
		if params.Ride.OfferingRide != nil {
			thread.RideInformation.OfferingRide = params.Ride.OfferingRide
		}
		if params.Ride.Source != "" {
			thread.RideInformation.Source = params.Ride.Source
		}
		if params.Ride.Destination != "" {
			thread.RideInformation.Destination = params.Ride.Destination
		}
		if err := t.threadModel.DB.Save(thread.RideInformation).Error; err != nil {
			t.RespondError(c, err)
			return
		}
	}

	if bookChanged {
		if err := t.threadModel.SetThreadBook(thread.ID, book); err != nil {
			t.RespondError(c, err)
			return
		}
		thread.Book = book
	}

	sanitizeThread(c, &thread)
	t.RespondOK(c, thread)
}

// DeleteThread godoc
// @Summary Delete board thread
// @ID deleteBoardThread
// @Tags board
// @Param threadID path uint true "Thread ID"
// @Success 200 {object} models.BoardThread
// @Security Bearer
// @Router /board/threads/{threadID} [delete]
func (t *Controller) DeleteThread(c *gin.Context) {
	threadID, err := services.GetUIntParam(c, "threadID")
	if err != nil {
		t.RespondErrorCode(c, http.StatusBadRequest, err)
		return
	}

	var thread models.BoardThread
	if err := t.threadModel.GetThreadByID(threadID, &thread, &models.GetBoardThreadByIDOptions{
		Preload: []string{"user", "ride", "posts"},
	}); err != nil {
		t.RespondError(c, err)
		return
	}

	if !canMutate(c, thread.UserID) {
		t.RespondError(c, lib.ErrorMustBeSelf)
		return
	}

	if err := t.threadModel.DeleteThread(&thread); err != nil {
		t.RespondError(c, err)
		return
	}
	t.removeThreadImageFiles(thread.ID)

	t.RespondOK(c, thread)
}
