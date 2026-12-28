package models

// BoardThreadBook attaches a catalog book to an exchange thread
type BoardThreadBook struct {
	BaseSchema
	ThreadID uint  `gorm:"unique_index:index_board_thread_books_on_thread_id;not null" json:"threadID"`
	BookID   uint  `gorm:"index:index_board_thread_books_on_book_id;not null" json:"bookID"`
	Book     *Book `json:"book,omitempty"`
	// Empty when the poster did not say
	Condition Condition `gorm:"size:16" json:"condition" swaggertype:"string" enums:",POOR,FAIR,GOOD,VERY_GOOD,LIKE_NEW,NEW"`
}

func (*BoardThreadBook) TableName() string {
	return "board_thread_books"
}

func IsValidBookCondition(c Condition) bool {
	switch c {
	case ConditionUndefined, ConditionPoor, ConditionFair, ConditionGood, ConditionVeryGood, ConditionLikeNew, ConditionNew:
		return true
	default:
		return false
	}
}
