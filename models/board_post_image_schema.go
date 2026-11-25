package models

type BoardPostImage struct {
	BaseSchema

	PostID uint `gorm:"index:index_board_post_images_on_post_id;not null" json:"postID"`
	Width  int  `gorm:"not null" json:"width"`
	Height int  `gorm:"not null" json:"height"`
}

func (*BoardPostImage) TableName() string {
	return "board_post_images"
}
