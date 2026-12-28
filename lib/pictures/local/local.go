package local

import (
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io/ioutil"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/disintegration/imaging"
	"go.uber.org/zap"
)

const (
	dirUserThumb        = "user/thumb"
	dirUserLarge        = "user/large"
	dirDormtrakDormroom = "dormtrak/dormroom"
	dirBoard            = "board"
	maxDormtrakPhotos   = 10
)

var ErrorMaxDormtrakPhotos = errors.New("max dormtrak photos")

// Pictures backend for local filesystem images
/*
Telos Structure:
/user/large/unixid.jpg
/user/thumb/unixid.jpg
/dormtrak/dormroom/dorm_room_id/n.jpg
/board/image_id.jpg
/ephmatch/unixid.jpg
*/

// Backend implements pictures.PictureBackend with a local file system.
// The file systems structure is specified above.
// I assume Telos refers to https://github.com/WilliamsStudentsOnline/telos
// but I do not know whether it's in use.
type Backend struct {
	path string
	log  *zap.SugaredLogger
}

func NewBackend(path string, log *zap.SugaredLogger) (*Backend, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	// Ensure (some) directories exist
	if _, statErr := os.Stat(absPath); os.IsNotExist(statErr) {
		err := os.MkdirAll(absPath, 0770)
		if err != nil {
			return nil, err
		}
	}

	// Warn if these sub directories don't exist
	requiredDirs := []string{dirUserThumb, dirUserLarge, dirDormtrakDormroom, dirBoard}
	for _, dir := range requiredDirs {
		fullPath := filepath.Join(absPath, dir)
		if _, statErr := os.Stat(fullPath); os.IsNotExist(statErr) {
			log.Warnf("missing picture directory: %s", fullPath)

			err := os.MkdirAll(fullPath, 0770)
			if err != nil {
				return nil, err
			}
		}
	}

	return &Backend{path: absPath, log: log}, nil
}

// DoesUserPhotoExists checks whether the user has a valid Facebook photo (both thumb and large)
func (b *Backend) DoesUserPhotoExists(unixID string) (bool, error) {
	// check for thumb
	existsThumb, err := b.DoesPhotoExists(unixID, dirUserThumb)
	if err != nil {
		return false, err
	}

	// check for large
	existsLarge, err := b.DoesPhotoExists(unixID, dirUserLarge)
	if err != nil {
		return false, err
	}

	return existsThumb && existsLarge, nil
}

func (b *Backend) SaveUserPhotoBoth(unixID string, img image.Image) error {
	var dualSaveWg sync.WaitGroup
	dualSaveErrors := make(chan error, 2)

	dualSaveWg.Add(1)
	go func(wg *sync.WaitGroup) {
		imgScaled := imaging.Fill(img, 300, 300, imaging.Center, imaging.Lanczos)
		err := b.SaveUserPhotoLarge(unixID, imgScaled)
		if err != nil {
			dualSaveErrors <- err
		}
		wg.Done()
	}(&dualSaveWg)

	dualSaveWg.Add(1)
	go func(wg *sync.WaitGroup) {
		imgThumb := imaging.Fill(img, 50, 50, imaging.Center, imaging.Lanczos)

		err := b.SaveUserPhotoThumb(unixID, imgThumb)
		if err != nil {
			dualSaveErrors <- err
		}
		wg.Done()
	}(&dualSaveWg)

	dualSaveWg.Wait()
	close(dualSaveErrors)

	// if multiple error occurs, returning only the first one should suffice
	err := <-dualSaveErrors
	return err
}

// Simply replace user profile thumb here
// All file names should be in the format `user/thumb/{userID}.jpg`
func (b *Backend) SaveUserPhotoThumb(unixID string, img image.Image) error {
	return b.saveUserProfile(img, unixID, dirUserThumb)
}

// Simply replace user profile large here
// All file names should be in the format `user/large/{userID}.jpg`
func (b *Backend) SaveUserPhotoLarge(unixID string, img image.Image) error {
	return b.saveUserProfile(img, unixID, dirUserLarge)
}

func (b *Backend) DoesPhotoExists(unixID string, category string) (bool, error) {
	path := filepath.Join(b.path, category, unixID+".jpg")

	_, statErr := os.Stat(path)
	if os.IsNotExist(statErr) {
		return false, nil
	} else if statErr != nil {
		return false, statErr
	}

	return true, nil
}

func (b *Backend) saveUserProfile(img image.Image, unixID string, category string) error {
	path := filepath.Join(b.path, category, unixID+".jpg")

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	err = jpeg.Encode(file, img, &jpeg.Options{Quality: 80})
	if err != nil {
		return err
	}

	return file.Close()
}

// All file names should be in the format `dormtrak/dormroom/{dormRoomID}/{reviewID}_{n}.jpg`
func (b *Backend) SaveDormRoom(dormRoomID uint, reviewID uint, img image.Image) error {
	dirPath := filepath.Join(b.path, dirDormtrakDormroom, strconv.Itoa(int(dormRoomID)))

	if _, statErr := os.Stat(dirPath); os.IsNotExist(statErr) {
		err := os.MkdirAll(dirPath, 0770)
		if err != nil {
			return err
		}
	}

	files, err := ioutil.ReadDir(dirPath)
	if err != nil {
		return err
	}

	// All file names should be in the format `dormRoomID/reviewID_n.jpg`
	// We parse find n+1
	maxN := -1
	for _, file := range files {
		var fileN, parsedReviewID int
		_, err := fmt.Sscanf(file.Name(), "%d_%d.jpg", &parsedReviewID, &fileN)
		if err != nil {
			continue
		}

		if uint(parsedReviewID) != reviewID {
			continue
		}

		if fileN > maxN {
			maxN = fileN
		}
	}

	if maxN > maxDormtrakPhotos {
		return ErrorMaxDormtrakPhotos
	}

	path := filepath.Join(dirPath, fmt.Sprintf("%d_%d.jpg", reviewID, maxN+1))

	file, err := os.Create(path)
	if err != nil {
		return err
	}

	err = jpeg.Encode(file, img, &jpeg.Options{Quality: 80})
	if err != nil {
		return err
	}

	return file.Close()
}

func (b *Backend) ListDormRoom(dormRoomID uint) ([]string, error) {
	dirPath := filepath.Join(b.path, dirDormtrakDormroom, strconv.Itoa(int(dormRoomID)))

	if _, statErr := os.Stat(dirPath); os.IsNotExist(statErr) {
		return nil, statErr
	}

	files, err := ioutil.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}

	pics := make([]string, len(files))

	for i := range files {
		pics[i] = files[i].Name()
	}

	return pics, nil
}

func (b *Backend) boardImagePath(imageID uint) string {
	return filepath.Join(b.path, dirBoard, strconv.FormatUint(uint64(imageID), 10)+".jpg")
}

func (b *Backend) SaveBoardImage(imageID uint, img image.Image) (err error) {
	path := b.boardImagePath(imageID)

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			file.Close()
			os.Remove(path)
		}
	}()

	if err = jpeg.Encode(file, img, &jpeg.Options{Quality: 80}); err != nil {
		return err
	}
	return file.Close()
}

func (b *Backend) DeleteBoardImage(imageID uint) error {
	err := os.Remove(b.boardImagePath(imageID))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (b *Backend) OpenPicture(relPath string) (*os.File, error) {
	// Cleaning against "/" drops any ".." that would climb above the picture root
	f, err := os.Open(filepath.Join(b.path, filepath.Clean("/"+relPath)))
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if info.IsDir() {
		f.Close()
		return nil, os.ErrNotExist
	}
	return f, nil
}
