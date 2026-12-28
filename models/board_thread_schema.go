package models

import "time"

// Board thread types
const (
	BoardThreadTypeDiscussion   = "discussion"
	BoardThreadTypeAnnouncement = "announcement"
	BoardThreadTypeJob          = "job"
	BoardThreadTypeExchange     = "exchange"
	BoardThreadTypeLostAndFound = "lostAndFound"
	BoardThreadTypeRide         = "ride"
)

// Thread intents: exchanges use selling/looking/trading, lost and found uses lost/found
const (
	BoardIntentSelling = "selling"
	BoardIntentLooking = "looking"
	BoardIntentTrading = "trading"
	BoardIntentLost    = "lost"
	BoardIntentFound   = "found"
)

// BoardThread is a unified campus board thread (discussions, listings, rides, etc.)
type BoardThread struct {
	BaseSchema

	Type  string `gorm:"index:index_board_threads_on_type;not null" json:"type"`
	Title string `gorm:"not null" json:"title"`

	UserID     uint   `gorm:"index:index_board_threads_on_user_id;not null" json:"userID"`
	User       *User  `json:"user,omitempty"`
	ExUserName string `json:"exUserName"`

	RepliesEnabled *bool      `gorm:"DEFAULT:true;not null" json:"repliesEnabled"`
	Resolved       *bool      `json:"resolved"`
	StartsAt       *time.Time `json:"startsAt"`
	EndsAt         *time.Time `json:"endsAt"`

	// Exchanges only
	Intent *string `gorm:"size:16;index:index_board_threads_on_intent" json:"intent,omitempty" enums:"selling,looking,trading,lost,found"`

	LastActive time.Time `gorm:"index:index_board_threads_on_last_active;not null" json:"lastActive"`
	ReplyCount int       `gorm:"DEFAULT:0;not null" json:"replyCount"`

	// Associations
	Posts           []*BoardPost          `gorm:"foreignkey:ThreadID;association_foreignkey:ID" json:"posts,omitempty"`
	RideInformation *BoardRideInformation `gorm:"foreignkey:ThreadID;association_foreignkey:ID" json:"ride,omitempty"`
	Poll            *BoardPoll            `gorm:"foreignkey:ThreadID;association_foreignkey:ID" json:"poll,omitempty"`
	Book            *BoardThreadBook      `gorm:"foreignkey:ThreadID;association_foreignkey:ID" json:"book,omitempty"`
	Body            string                `gorm:"-" json:"body,omitempty"` // hydrated from OP for API convenience
	ImageCount      int                   `gorm:"-" json:"imageCount,omitempty"`

	CreatedTime time.Time `gorm:"-" json:"createdAt"`
}

func (*BoardThread) TableName() string {
	return "board_threads"
}

func NewBoardThreadByID(id uint) *BoardThread {
	return &BoardThread{
		BaseSchema: BaseSchema{ID: id},
	}
}

func (t *BoardThread) BeforeCreate() error {
	if t.LastActive.IsZero() {
		t.LastActive = time.Now()
	}
	return nil
}

func (t *BoardThread) AfterFind() (err error) {
	t.CreatedTime = t.CreatedAt
	return
}

// BoardTypeHasIntent reports whether threads of this type require an intent
func BoardTypeHasIntent(threadType string) bool {
	return threadType == BoardThreadTypeExchange || threadType == BoardThreadTypeLostAndFound
}

// IsValidBoardIntent reports whether intent is allowed for the thread type
func IsValidBoardIntent(threadType, intent string) bool {
	switch threadType {
	case BoardThreadTypeExchange:
		return intent == BoardIntentSelling || intent == BoardIntentLooking || intent == BoardIntentTrading
	case BoardThreadTypeLostAndFound:
		return intent == BoardIntentLost || intent == BoardIntentFound
	default:
		return false
	}
}

func IsValidBoardThreadType(typ string) bool {
	switch typ {
	case BoardThreadTypeDiscussion, BoardThreadTypeAnnouncement, BoardThreadTypeJob,
		BoardThreadTypeExchange, BoardThreadTypeLostAndFound, BoardThreadTypeRide:
		return true
	default:
		return false
	}
}
