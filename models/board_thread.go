package models

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/WilliamsStudentsOnline/wso-go/lib"
	"github.com/jinzhu/gorm"
	"go.uber.org/zap"
)

type BoardThreadModel struct {
	*BaseModel
}

func NewBoardThreadModel(db *gorm.DB, log *zap.SugaredLogger) *BoardThreadModel {
	return &BoardThreadModel{BaseModel: NewBaseModel(db, log)}
}

type GetBoardThreadsOptions struct {
	// opaque "sortValue|id"; wins over Offset when set
	Cursor *string `json:"cursor" form:"cursor"`
	Offset *uint   `json:"offset" form:"offset"`
	Limit  *uint   `json:"limit" form:"limit"`

	// activity (default), created, startsAt
	Sort string `json:"sort" form:"sort"`
	// only for Sort=startsAt (nulls last)
	IncludeNull bool `json:"includeNull" form:"includeNull"`

	Types        []string `json:"type" form:"type[]"`
	Resolved     *bool    `json:"resolved" form:"resolved"`
	OfferingRide *bool    `json:"offeringRide" form:"offeringRide"`
	UserID       *uint    `json:"userID" form:"userID"`
	// Exchanges with this book attached
	BookID *uint `json:"bookID" form:"bookID"`

	Preload []string `json:"preload" form:"preload[]"`
}

func (o *GetBoardThreadsOptions) sortMode() string {
	switch o.Sort {
	case "created", "startsAt":
		return o.Sort
	default:
		return "activity"
	}
}

func (o *GetBoardThreadsOptions) Order(db *gorm.DB) *gorm.DB {
	switch o.sortMode() {
	case "created":
		return db.Order("board_threads.created_at desc, board_threads.id desc", true)
	case "startsAt":
		if o.IncludeNull {
			return db.Order("board_threads.starts_at is null asc, board_threads.starts_at desc, board_threads.id desc", true)
		}
		return db.Order("board_threads.starts_at desc, board_threads.id desc", true)
	default:
		return db.Order("board_threads.last_active desc, board_threads.id desc", true)
	}
}

func (o *GetBoardThreadsOptions) Paginate(db *gorm.DB) *gorm.DB {
	db = o.Order(db)
	if o.Cursor != nil && *o.Cursor != "" {
		sortVal, id, err := parseBoardCursor(*o.Cursor)
		if err == nil {
			switch o.sortMode() {
			case "created":
				db = db.Where(
					"(board_threads.created_at < ?) OR (board_threads.created_at = ? AND board_threads.id < ?)",
					sortVal, sortVal, id,
				)
			case "startsAt":
				db = db.Where(
					"(board_threads.starts_at < ?) OR (board_threads.starts_at = ? AND board_threads.id < ?)",
					sortVal, sortVal, id,
				)
			default:
				db = db.Where(
					"(board_threads.last_active < ?) OR (board_threads.last_active = ? AND board_threads.id < ?)",
					sortVal, sortVal, id,
				)
			}
		}
	} else if o.Offset != nil {
		db = db.Offset(*o.Offset)
	}
	if o.Limit != nil {
		db = db.Limit(*o.Limit)
	} else {
		db = db.Limit(50)
	}
	return db
}

func (o *GetBoardThreadsOptions) Preloader(db *gorm.DB) *gorm.DB {
	// default: author, ride, OP (for body preview)
	if o.Preload == nil {
		return db.Preload("User").Preload("RideInformation").Preload("Poll").Preload("Book").Preload("Book.Book").Preload("Posts", func(db *gorm.DB) *gorm.DB {
			return db.Where("board_posts.is_op = ?", true)
		})
	}
	if stringsContains(o.Preload, "user") {
		db = db.Preload("User")
	}
	if stringsContains(o.Preload, "ride") {
		db = db.Preload("RideInformation")
	}
	if stringsContains(o.Preload, "poll") {
		db = db.Preload("Poll")
	}
	if stringsContains(o.Preload, "book") {
		db = db.Preload("Book").Preload("Book.Book")
	}
	if stringsContains(o.Preload, "posts") {
		db = db.Preload("Posts", func(db *gorm.DB) *gorm.DB {
			return db.Order("board_posts.created_at asc")
		})
	}
	if stringsContains(o.Preload, "postsUsers") {
		db = db.Preload("Posts.User")
	}
	return db
}

func (o *GetBoardThreadsOptions) Filter(db *gorm.DB) *gorm.DB {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	// rides: starts_at is departure (show today+); others: publish window (hide not-yet-started)
	db = db.Where(`(
		(board_threads.type = ? AND (board_threads.starts_at IS NULL OR board_threads.starts_at >= ?))
		OR
		(board_threads.type <> ? AND (board_threads.starts_at IS NULL OR board_threads.starts_at <= ?))
	)`, BoardThreadTypeRide, today, BoardThreadTypeRide, now)
	db = db.Where("board_threads.ends_at IS NULL OR board_threads.ends_at > ?", now)

	if len(o.Types) > 0 {
		valid := make([]string, 0, len(o.Types))
		for _, t := range o.Types {
			if IsValidBoardThreadType(t) {
				valid = append(valid, t)
			}
		}
		if len(valid) > 0 {
			db = db.Where("board_threads.type IN (?)", valid)
		}
	}

	if o.Resolved != nil {
		if *o.Resolved {
			db = db.Where("board_threads.resolved = ?", true)
		} else {
			db = db.Where("board_threads.resolved IS NULL OR board_threads.resolved = ?", false)
		}
	}

	if o.UserID != nil {
		db = db.Where("board_threads.user_id = ?", *o.UserID)
	}

	if o.BookID != nil {
		db = db.Joins("JOIN board_thread_books ON board_thread_books.thread_id = board_threads.id AND board_thread_books.deleted_at IS NULL").
			Where("board_thread_books.book_id = ?", *o.BookID)
	}

	if o.OfferingRide != nil {
		db = db.Joins("JOIN board_ride_information ON board_ride_information.thread_id = board_threads.id AND board_ride_information.deleted_at IS NULL").
			Where("board_ride_information.offering_ride = ?", *o.OfferingRide)
	}

	if o.sortMode() == "startsAt" && !o.IncludeNull {
		db = db.Where("board_threads.starts_at IS NOT NULL")
	}

	return db
}

func (o *GetBoardThreadsOptions) Run(db *gorm.DB) *gorm.DB {
	db = o.Filter(db)
	db = o.Paginate(db)
	db = o.Preloader(db)
	return db
}

func parseBoardCursor(cursor string) (time.Time, uint, error) {
	parts := strings.SplitN(cursor, "|", 2)
	if len(parts) != 2 {
		return time.Time{}, 0, fmt.Errorf("invalid cursor")
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		t, err = time.Parse(time.RFC3339, parts[0])
		if err != nil {
			return time.Time{}, 0, err
		}
	}
	id64, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return time.Time{}, 0, err
	}
	return t, uint(id64), nil
}

func BoardCursorForThread(t *BoardThread, sort string) string {
	var sortVal time.Time
	switch sort {
	case "created":
		sortVal = t.CreatedAt
	case "startsAt":
		if t.StartsAt != nil {
			sortVal = *t.StartsAt
		}
	default:
		sortVal = t.LastActive
	}
	return sortVal.UTC().Format(time.RFC3339Nano) + "|" + strconv.FormatUint(uint64(t.ID), 10)
}

func (m *BoardThreadModel) GetThreads(threads *[]*BoardThread, opts *GetBoardThreadsOptions) error {
	db := m.DB
	if opts != nil {
		db = opts.Run(db)
	}
	if err := db.Find(threads).Error; err != nil {
		return err
	}
	for _, t := range *threads {
		hydrateThreadBody(t)
		// list only needs Body
		t.Posts = nil
	}
	return fillImageCounts(m.DB, *threads)
}

func (m *BoardThreadModel) CountThreads(opts *GetBoardThreadsOptions) (int, error) {
	db := m.DB.Model(&BoardThread{})
	if opts != nil {
		db = opts.Filter(db)
	}
	var count int
	err := db.Count(&count).Error
	return count, err
}

type GetBoardThreadByIDOptions struct {
	Preload []string `json:"preload" form:"preload[]"`
}

func (o *GetBoardThreadByIDOptions) Preloader(db *gorm.DB) *gorm.DB {
	if o.Preload == nil {
		db = db.Preload("User").Preload("RideInformation").Preload("Posts", func(db *gorm.DB) *gorm.DB {
			return db.Order("board_posts.created_at asc")
		}).Preload("Posts.User").Preload("Posts.Images", preloadPostImages).Preload("Poll").Preload("Poll.Options", preloadPollOptions).Preload("Book").Preload("Book.Book")
		return db
	}
	if stringsContains(o.Preload, "user") {
		db = db.Preload("User")
	}
	if stringsContains(o.Preload, "ride") {
		db = db.Preload("RideInformation")
	}
	if stringsContains(o.Preload, "poll") {
		db = db.Preload("Poll").Preload("Poll.Options", preloadPollOptions)
	}
	if stringsContains(o.Preload, "book") {
		db = db.Preload("Book").Preload("Book.Book")
	}
	if stringsContains(o.Preload, "posts") {
		db = db.Preload("Posts", func(db *gorm.DB) *gorm.DB {
			return db.Order("board_posts.created_at asc")
		}).Preload("Posts.Images", preloadPostImages)
	}
	if stringsContains(o.Preload, "postsUsers") {
		db = db.Preload("Posts.User")
	}
	return db
}

func (o *GetBoardThreadByIDOptions) Run(db *gorm.DB) *gorm.DB {
	return o.Preloader(db)
}

func (m *BoardThreadModel) GetThreadByID(id uint, t *BoardThread, opts *GetBoardThreadByIDOptions) error {
	db := m.DB
	if opts == nil {
		opts = &GetBoardThreadByIDOptions{}
	}
	db = opts.Run(db)
	err := db.First(t, id).Error
	if err != nil {
		return err
	}
	hydrateThreadBody(t)
	return fillImageCounts(m.DB, []*BoardThread{t})
}

func hydrateThreadBody(t *BoardThread) {
	for _, p := range t.Posts {
		if p.IsOP != nil && *p.IsOP {
			t.Body = p.Content
			return
		}
	}
	if len(t.Posts) > 0 {
		t.Body = t.Posts[0].Content
	}
}

func (m *BoardThreadModel) DoesThreadExist(id uint) (bool, error) {
	var count int
	err := m.DB.Model(&BoardThread{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (m *BoardThreadModel) CreateThread(t *BoardThread, body string, ride *BoardRideInformation, poll *BoardPoll, book *BoardThreadBook) error {
	tx := m.DB.Begin()
	if err := tx.Error; err != nil {
		return err
	}

	if t.LastActive.IsZero() {
		t.LastActive = time.Now()
	}
	t.ReplyCount = 0
	if t.RepliesEnabled == nil {
		t.RepliesEnabled = lib.TruePtr()
	}

	if err := tx.Create(t).Error; err != nil {
		tx.Rollback()
		return err
	}

	op := &BoardPost{
		ThreadID:   t.ID,
		UserID:     t.UserID,
		ExUserName: t.ExUserName,
		Content:    body,
		IsOP:       lib.TruePtr(),
	}
	if err := tx.Create(op).Error; err != nil {
		tx.Rollback()
		return err
	}

	if ride != nil {
		ride.ThreadID = t.ID
		if err := tx.Create(ride).Error; err != nil {
			tx.Rollback()
			return err
		}
		t.RideInformation = ride
	}

	if poll != nil {
		poll.ThreadID = t.ID
		if err := tx.Create(poll).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	if book != nil {
		book.ThreadID = t.ID
		if err := tx.Create(book).Error; err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	t.Posts = []*BoardPost{op}
	t.Body = body
	return m.DB.Preload("User").Preload("RideInformation").Preload("Poll").Preload("Poll.Options", preloadPollOptions).
		Preload("Book").Preload("Book.Book").First(t, t.ID).Error
}

func (m *BoardThreadModel) UpdateThread(t *BoardThread) error {
	return m.DB.Save(t).Error
}

func (m *BoardThreadModel) UpdateOPContent(threadID uint, content string) error {
	return m.DB.Model(&BoardPost{}).
		Where("thread_id = ? AND is_op = ?", threadID, true).
		Update("content", content).Error
}

func (m *BoardThreadModel) DeleteThread(t *BoardThread) error {
	tx := m.DB.Begin()
	if err := tx.Error; err != nil {
		return err
	}

	if err := tx.Where("thread_id = ?", t.ID).Delete(&BoardPost{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Where("post_id IN (?)", threadPostIDs(tx, t.ID)).Delete(&BoardPostImage{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Where("thread_id = ?", t.ID).Delete(&BoardRideInformation{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Where("thread_id = ?", t.ID).Delete(&BoardThreadBook{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	pollIDs := tx.Model(&BoardPoll{}).Select("id").Where("thread_id = ?", t.ID).QueryExpr()
	if err := tx.Where("poll_id IN (?)", pollIDs).Delete(&BoardPollVote{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Where("poll_id IN (?)", pollIDs).Delete(&BoardPollOption{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Where("thread_id = ?", t.ID).Delete(&BoardPoll{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Delete(t).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

// SetThreadBook attaches, replaces, or (nil) removes a thread's book
func (m *BoardThreadModel) SetThreadBook(threadID uint, book *BoardThreadBook) error {
	tx := m.DB.Begin()
	if err := tx.Error; err != nil {
		return err
	}
	// hard delete so the unique thread_id index allows a replacement
	if err := tx.Unscoped().Where("thread_id = ?", threadID).Delete(&BoardThreadBook{}).Error; err != nil {
		tx.Rollback()
		return err
	}
	if book != nil {
		book.ID = 0
		book.ThreadID = threadID
		if err := tx.Create(book).Error; err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}
