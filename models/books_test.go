package models_test

import (
	"testing"

	"github.com/WilliamsStudentsOnline/wso-go/lib"
	utils "github.com/WilliamsStudentsOnline/wso-go/lib/test_utils"
	. "github.com/WilliamsStudentsOnline/wso-go/models"
	testify "github.com/stretchr/testify/assert"
	"go.uber.org/zap/zaptest"
)

func TestBookModel_CreateBook(t *testing.T) {
	assert := testify.New(t)
	db := utils.SetupServiceTest(assert)

	m := NewBookModel(db, zaptest.NewLogger(t).Sugar())

	book := Book{
		Title: "The C Programming Language",
		Authors: []string{
			"Brian W. Kernighan",
			"Dennis M. Ritchie",
		},
		Isbn:     "9780131103627",
		InfoLink: lib.StrToPtr("https://books.google.com/books/about/The_C_Programming_Language.html?id=HHhGAAAAYAAJ"),
	}

	assert.NoError(m.CreateBook(&book))

	var res Book
	assert.NoError(db.Find(&res).First(&res).Error)
	assert.Equal(book.ID, res.ID)
	assert.Equal(book.Title, res.Title)
	assert.Equal(book.Authors, res.Authors)
	assert.Equal(book.Isbn, res.Isbn)
	assert.Equal(book.InfoLink, res.InfoLink)

	var count int
	assert.NoError(m.CreateBook(&book))
	assert.NoError(db.Model(&Book{}).Where("books.isbn = ?", "9780131103627").Count(&count).Error)
	assert.Equal(1, count)

}
