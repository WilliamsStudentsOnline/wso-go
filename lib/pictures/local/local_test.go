package local_test

import (
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/WilliamsStudentsOnline/wso-go/lib/pictures/local"
	"github.com/WilliamsStudentsOnline/wso-go/lib/test_utils"
	testify "github.com/stretchr/testify/assert"
	"go.uber.org/zap/zaptest"
)

func TestUserPhoto(t *testing.T) {
	assert := testify.New(t)
	logger := zaptest.NewLogger(t).Sugar()

	unixID := "ys5" // example unixID
	tempPath := t.TempDir()
	backend, err := local.NewBackend(tempPath, logger)
	assert.NoError(err)

	// check that no user image exists now
	exists, err := backend.DoesUserPhotoExists(unixID)
	if assert.NoError(err) {
		assert.False(exists)
	}

	// Test 1: save an image that's smaller than the max size
	img_smaller := test_utils.CreateTestImage(100, 100)
	err = backend.SaveUserPhotoBoth(unixID, img_smaller)
	assert.NoError(err)

	// Test 2: save an image that's larger than the max size
	img_larger := test_utils.CreateTestImage(1024, 1024)
	err = backend.SaveUserPhotoBoth(unixID, img_larger)
	assert.NoError(err)

	// Test 3: save an image that's not square
	img_not_square := test_utils.CreateTestImage(800, 200)
	err = backend.SaveUserPhotoBoth(unixID, img_not_square)
	assert.NoError(err)

	// check that the file exists now
	exists, err = backend.DoesUserPhotoExists(unixID)
	if assert.NoError(err) {
		assert.True(exists)
	}
}

func TestBoardImage(t *testing.T) {
	assert := testify.New(t)
	dir := t.TempDir()
	backend, err := local.NewBackend(dir, zaptest.NewLogger(t).Sugar())
	assert.NoError(err)

	assert.NoError(backend.SaveBoardImage(7, test_utils.CreateTestImage(10, 10)))
	f, err := backend.OpenPicture("board/7.jpg")
	if assert.NoError(err) {
		assert.NoError(f.Close())
	}

	assert.Error(backend.SaveBoardImage(8, image.NewRGBA(image.Rect(0, 0, 1<<16, 1))))
	entries, err := os.ReadDir(filepath.Join(dir, "board"))
	assert.NoError(err)
	assert.Len(entries, 1)

	assert.NoError(backend.DeleteBoardImage(7))
	assert.NoError(backend.DeleteBoardImage(7))
	_, err = backend.OpenPicture("board/7.jpg")
	assert.True(os.IsNotExist(err))
}
