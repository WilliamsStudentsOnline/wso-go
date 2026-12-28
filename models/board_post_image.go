package models

import (
	"errors"

	"github.com/jinzhu/gorm"
	"go.uber.org/zap"
)

const MaxBoardPostImages = 4

var ErrBoardPostImageLimit = errors.New("board post image limit reached")

type BoardPostImageModel struct {
	*BaseModel
}

func NewBoardPostImageModel(db *gorm.DB, log *zap.SugaredLogger) *BoardPostImageModel {
	return &BoardPostImageModel{BaseModel: NewBaseModel(db, log)}
}

func (m *BoardPostImageModel) GetImageByID(id uint, image *BoardPostImage) error {
	return m.DB.
		Joins("JOIN board_posts ON board_posts.id = board_post_images.post_id AND board_posts.deleted_at IS NULL").
		Joins("JOIN board_threads ON board_threads.id = board_posts.thread_id AND board_threads.deleted_at IS NULL").
		Where("board_post_images.id = ?", id).
		First(image).Error
}

func (m *BoardPostImageModel) CreateImage(image *BoardPostImage, store func() error) error {
	tx := m.DB.Begin()
	if err := tx.Error; err != nil {
		return err
	}
	defer tx.RollbackUnlessCommitted()

	var post BoardPost
	if err := tx.Set("gorm:query_option", "FOR UPDATE").First(&post, image.PostID).Error; err != nil {
		return err
	}

	var count int
	if err := tx.Model(&BoardPostImage{}).Where("post_id = ?", image.PostID).Count(&count).Error; err != nil {
		return err
	}
	if count >= MaxBoardPostImages {
		return ErrBoardPostImageLimit
	}

	if err := tx.Create(image).Error; err != nil {
		return err
	}
	if err := store(); err != nil {
		return err
	}
	return tx.Commit().Error
}

func (m *BoardPostImageModel) DeleteImage(image *BoardPostImage) error {
	return m.DB.Delete(image).Error
}

func (m *BoardPostImageModel) GetAllImageIDsByPostID(postID uint) (ids []uint, err error) {
	err = m.DB.Unscoped().Model(&BoardPostImage{}).Where("post_id = ?", postID).Pluck("id", &ids).Error
	return
}

func (m *BoardPostImageModel) GetAllImageIDsByThreadID(threadID uint) (ids []uint, err error) {
	err = m.DB.Unscoped().Model(&BoardPostImage{}).
		Where("post_id IN (?)", threadPostIDs(m.DB, threadID)).
		Pluck("id", &ids).Error
	return
}

func threadPostIDs(db *gorm.DB, threadID uint) interface{} {
	return db.Unscoped().Model(&BoardPost{}).Select("id").Where("thread_id = ?", threadID).QueryExpr()
}
