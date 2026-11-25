package models_test

import (
	"errors"
	"sync"
	"testing"

	utils "github.com/WilliamsStudentsOnline/wso-go/lib/test_utils"
	"github.com/WilliamsStudentsOnline/wso-go/models"
	"github.com/jinzhu/gorm"
	testify "github.com/stretchr/testify/assert"
	"go.uber.org/zap/zaptest"
)

func createImageTestThread(assert *testify.Assertions, tm *models.BoardThreadModel) *models.BoardThread {
	thread := &models.BoardThread{Type: models.BoardThreadTypeDiscussion, Title: "t", UserID: 1}
	assert.NoError(tm.CreateThread(thread, "body", nil, nil, nil))
	return thread
}

func storeOK() error { return nil }

func TestBoardPostImageModel_CapHoldsUnderConcurrency(t *testing.T) {
	assert := testify.New(t)
	db := utils.SetupServiceTest(assert)
	log := zaptest.NewLogger(t).Sugar()
	im := models.NewBoardPostImageModel(db, log)
	op := createImageTestThread(assert, models.NewBoardThreadModel(db, log)).Posts[0]

	var wg sync.WaitGroup
	errs := make(chan error, 12)
	for i := 0; i < cap(errs); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- im.CreateImage(&models.BoardPostImage{PostID: op.ID}, storeOK)
		}()
	}
	wg.Wait()
	close(errs)

	created := 0
	for err := range errs {
		if err == nil {
			created++
			continue
		}
		assert.Equal(models.ErrBoardPostImageLimit, err)
	}
	assert.Equal(models.MaxBoardPostImages, created)

	var count int
	assert.NoError(db.Model(&models.BoardPostImage{}).Count(&count).Error)
	assert.Equal(models.MaxBoardPostImages, count)
}

func TestBoardPostImageModel_StoreFailureLeavesNoRow(t *testing.T) {
	assert := testify.New(t)
	db := utils.SetupServiceTest(assert)
	log := zaptest.NewLogger(t).Sugar()
	im := models.NewBoardPostImageModel(db, log)
	op := createImageTestThread(assert, models.NewBoardThreadModel(db, log)).Posts[0]

	storeErr := errors.New("disk full")
	err := im.CreateImage(&models.BoardPostImage{PostID: op.ID}, func() error { return storeErr })
	assert.Equal(storeErr, err)

	var count int
	assert.NoError(db.Unscoped().Model(&models.BoardPostImage{}).Count(&count).Error)
	assert.Equal(0, count)
}

func TestBoardPostImageModel_DeleteCascades(t *testing.T) {
	assert := testify.New(t)
	db := utils.SetupServiceTest(assert)
	log := zaptest.NewLogger(t).Sugar()
	im := models.NewBoardPostImageModel(db, log)
	pm := models.NewBoardPostModel(db, log)
	tm := models.NewBoardThreadModel(db, log)

	thread := createImageTestThread(assert, tm)
	other := createImageTestThread(assert, tm)
	reply := &models.BoardPost{UserID: 1, Content: "reply"}
	assert.NoError(pm.CreateReply(thread.ID, reply))

	opImage := &models.BoardPostImage{PostID: thread.Posts[0].ID}
	replyImage := &models.BoardPostImage{PostID: reply.ID}
	otherImage := &models.BoardPostImage{PostID: other.Posts[0].ID}
	for _, image := range []*models.BoardPostImage{opImage, replyImage, otherImage} {
		assert.NoError(im.CreateImage(image, storeOK))
	}

	assert.NoError(pm.DeletePost(reply))
	var got models.BoardPostImage
	assert.True(gorm.IsRecordNotFoundError(im.GetImageByID(replyImage.ID, &got)))
	assert.NoError(im.GetImageByID(opImage.ID, &got))
	assert.True(gorm.IsRecordNotFoundError(im.CreateImage(&models.BoardPostImage{PostID: reply.ID}, storeOK)))

	assert.NoError(tm.DeleteThread(thread))
	var live []uint
	assert.NoError(db.Model(&models.BoardPostImage{}).Pluck("id", &live).Error)
	assert.Equal([]uint{otherImage.ID}, live)

	ids, err := im.GetAllImageIDsByThreadID(thread.ID)
	assert.NoError(err)
	assert.ElementsMatch([]uint{opImage.ID, replyImage.ID}, ids)
}

func TestBoardPostImageModel_GetHidesImagesOfDeletedParents(t *testing.T) {
	assert := testify.New(t)
	db := utils.SetupServiceTest(assert)
	log := zaptest.NewLogger(t).Sugar()
	im := models.NewBoardPostImageModel(db, log)
	tm := models.NewBoardThreadModel(db, log)

	for _, table := range []string{"board_posts", "board_threads"} {
		thread := createImageTestThread(assert, tm)
		image := &models.BoardPostImage{PostID: thread.Posts[0].ID}
		assert.NoError(im.CreateImage(image, storeOK))
		parentID := thread.ID
		if table == "board_posts" {
			parentID = thread.Posts[0].ID
		}
		assert.NoError(db.Exec("UPDATE "+table+" SET deleted_at = NOW() WHERE id = ?", parentID).Error)
		assert.True(gorm.IsRecordNotFoundError(im.GetImageByID(image.ID, &models.BoardPostImage{})), table)
	}
}

func TestBoardPostImageModel_PostEditDoesNotReviveImage(t *testing.T) {
	assert := testify.New(t)
	db := utils.SetupServiceTest(assert)
	log := zaptest.NewLogger(t).Sugar()
	im := models.NewBoardPostImageModel(db, log)
	pm := models.NewBoardPostModel(db, log)
	op := createImageTestThread(assert, models.NewBoardThreadModel(db, log)).Posts[0]
	image := &models.BoardPostImage{PostID: op.ID}
	assert.NoError(im.CreateImage(image, storeOK))

	var post models.BoardPost
	assert.NoError(pm.GetPostByID(op.ID, &post))
	assert.Len(post.Images, 1)
	assert.NoError(im.DeleteImage(image))
	assert.NoError(pm.UpdatePost(&post))
	assert.True(gorm.IsRecordNotFoundError(im.GetImageByID(image.ID, &models.BoardPostImage{})))
}
