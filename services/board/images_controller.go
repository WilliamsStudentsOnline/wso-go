package board

import (
	"errors"
	"net/http"

	"github.com/WilliamsStudentsOnline/wso-go/lib"
	"github.com/WilliamsStudentsOnline/wso-go/lib/pictures"
	"github.com/WilliamsStudentsOnline/wso-go/models"
	"github.com/WilliamsStudentsOnline/wso-go/services"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
)

// UploadImage godoc
// @Summary Attach an image to one of your own posts
// @Description JPEG, PNG, WebP, or GIF (first frame only), at most 10 MB, 25 megapixels, and 12000 pixels per side; at most 4 images per post. Bytes are served to logged-in users at /pic/board/{imageID}.jpg.
// @ID uploadBoardPostImage
// @Tags board
// @Accept multipart/form-data
// @Produce json
// @Param postID path uint true "Post ID (opening post or reply)"
// @Param file formData file true "Image"
// @Success 201 {object} models.BoardPostImage
// @Failure 400 {object} services.BaseErrorResponse "1100: could not parse malformed request data; 2431: image must be a valid JPEG, PNG, WebP, or GIF; 2433: image must be at most 12000 pixels per side and 25 megapixels; 2434: posts can have at most 4 images"
// @Failure 403 {object} services.BaseErrorResponse "1331: must be self"
// @Failure 404 {object} services.BaseErrorResponse "2414: board post cannot be found"
// @Failure 413 {object} services.BaseErrorResponse "2432: image upload must be at most 10 MB"
// @Failure 500 {object} services.BaseErrorResponse "1160: unable to save uploaded picture"
// @Security Bearer
// @Router /board/posts/{postID}/images [post]
func (t *Controller) UploadImage(c *gin.Context) {
	postID, err := services.GetUIntParam(c, "postID")
	if err != nil {
		t.RespondErrorCode(c, http.StatusBadRequest, err)
		return
	}

	var post models.BoardPost
	if err := t.postModel.GetPostByID(postID, &post); err != nil {
		if gorm.IsRecordNotFoundError(err) {
			t.RespondAPIError(c, lib.ErrorBoardPostNotFound)
			return
		}
		t.RespondError(c, err)
		return
	}

	if post.UserID != services.GetUserID(c) {
		t.RespondError(c, lib.ErrorMustBeSelf)
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, pictures.MaxBoardUploadBytes)
	formFile, err := c.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			t.RespondAPIError(c, lib.ErrorBoardImageTooLarge)
			return
		}
		t.RespondBadBind(c, err)
		return
	}

	file, err := formFile.Open()
	if err != nil {
		t.RespondErrorCode(c, http.StatusBadRequest, err)
		return
	}
	defer file.Close()

	img, err := pictures.PrepareBoardImage(file)
	if err != nil {
		t.RespondError(c, err)
		return
	}

	image := &models.BoardPostImage{
		PostID: post.ID,
		Width:  img.Bounds().Dx(),
		Height: img.Bounds().Dy(),
	}
	err = t.imageModel.CreateImage(image, func() error {
		if err := t.pictureBackend.SaveBoardImage(image.ID, img); err != nil {
			c.Error(err)
			return lib.ErrorUnableToSavePicture
		}
		return nil
	})
	if err != nil {
		if image.ID != 0 {
			t.removeImageFiles([]uint{image.ID})
		}
		if errors.Is(err, models.ErrBoardPostImageLimit) {
			err = lib.ErrorBoardTooManyImages
		} else if gorm.IsRecordNotFoundError(err) {
			err = lib.ErrorBoardPostNotFound
		}
		t.RespondError(c, err)
		return
	}

	t.RespondCreated(c, image)
}

// DeleteImage godoc
// @Summary Delete an image from a post
// @ID deleteBoardPostImage
// @Tags board
// @Produce json
// @Param imageID path uint true "Image ID"
// @Success 200 {object} models.BoardPostImage
// @Failure 403 {object} services.BaseErrorResponse "1331: must be self"
// @Failure 404 {object} services.BaseErrorResponse "2435: board image cannot be found"
// @Failure 500 {object} services.BaseErrorResponse
// @Security Bearer
// @Router /board/images/{imageID} [delete]
func (t *Controller) DeleteImage(c *gin.Context) {
	imageID, err := services.GetUIntParam(c, "imageID")
	if err != nil {
		t.RespondErrorCode(c, http.StatusBadRequest, err)
		return
	}

	var image models.BoardPostImage
	var post models.BoardPost
	err = t.imageModel.GetImageByID(imageID, &image)
	if err == nil {
		err = t.postModel.GetPostByID(image.PostID, &post)
	}
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			t.RespondAPIError(c, lib.ErrorBoardImageNotFound)
			return
		}
		t.RespondError(c, err)
		return
	}

	if !canMutate(c, post.UserID) {
		t.RespondError(c, lib.ErrorMustBeSelf)
		return
	}

	if err := t.imageModel.DeleteImage(&image); err != nil {
		t.RespondError(c, err)
		return
	}
	t.removeImageFiles([]uint{image.ID})

	t.RespondOK(c, image)
}

func (t *Controller) removeThreadImageFiles(threadID uint) {
	ids, err := t.imageModel.GetAllImageIDsByThreadID(threadID)
	if err != nil {
		t.Log.Warnw("board image file lookup failed", "threadID", threadID, "err", err)
		return
	}
	t.removeImageFiles(ids)
}

func (t *Controller) removePostImageFiles(postID uint) {
	ids, err := t.imageModel.GetAllImageIDsByPostID(postID)
	if err != nil {
		t.Log.Warnw("board image file lookup failed", "postID", postID, "err", err)
		return
	}
	t.removeImageFiles(ids)
}

func (t *Controller) removeImageFiles(ids []uint) {
	for _, id := range ids {
		if err := t.pictureBackend.DeleteBoardImage(id); err != nil {
			t.Log.Warnw("board image file removal failed", "imageID", id, "err", err)
		}
	}
}
