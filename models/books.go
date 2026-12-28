package models

import (
	"github.com/jinzhu/gorm"
	"go.uber.org/zap"
)

type BookModel struct {
	*BaseModel
}

func NewBookModel(db *gorm.DB, log *zap.SugaredLogger) *BookModel {
	return &BookModel{
		BaseModel: NewBaseModel(db, log),
	}
}

func (m *BookModel) CreateBook(b *Book) (err error) {
	err = m.DB.FirstOrCreate(b, &Book{Isbn: b.Isbn}).Error
	if err != nil {
		return err
	}

	err = m.DB.Find(b).First(b).Error
	return
}
