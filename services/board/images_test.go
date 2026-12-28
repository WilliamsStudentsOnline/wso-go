package board_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/WilliamsStudentsOnline/wso-go/config"
	"github.com/WilliamsStudentsOnline/wso-go/lib"
	"github.com/WilliamsStudentsOnline/wso-go/lib/auth"
	"github.com/WilliamsStudentsOnline/wso-go/lib/pictures"
	utils "github.com/WilliamsStudentsOnline/wso-go/lib/test_utils"
	"github.com/WilliamsStudentsOnline/wso-go/models"
	. "github.com/WilliamsStudentsOnline/wso-go/services/board"
	"github.com/WilliamsStudentsOnline/wso-go/services/pic"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	testify "github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
)

type imageEnv struct {
	t      *testing.T
	assert *testify.Assertions
	db     *gorm.DB
	cfg    *config.Config
	author models.User
	router *gin.Engine
}

func setupImages(t *testing.T) *imageEnv {
	assert := testify.New(t)
	e := &imageEnv{t: t, assert: assert, db: utils.SetupServiceTest(assert), cfg: utils.SetupConfig()}
	e.cfg.PictureBackend = pictures.PictureBackendLocal
	e.cfg.PictureLocalPath = t.TempDir()
	e.author = models.User{Type: models.UserTypeStudent, UnixID: "author", Name: "Author"}
	require.NoError(t, e.db.Create(&e.author).Error)
	e.router = e.routerFor(e.author.ID, writerScopes()...)
	return e
}

func (e *imageEnv) routerFor(userID uint, scopes ...string) *gin.Engine {
	router := utils.SetupRouter(scopes...)
	if userID != 0 {
		utils.AddUserContexts(router, userID)
	}
	SetupRouter(router, e.db, e.cfg, zaptest.NewLogger(e.t).Sugar())
	picGroup := router.Group("/pic")
	picGroup.Use(auth.RequireScopes(auth.ScopeUsers))
	pic.SetupRouter(picGroup, e.db, e.cfg, zaptest.NewLogger(e.t).Sugar())
	return router
}

func (e *imageEnv) createThread() *models.BoardThread {
	var thread models.BoardThread
	code := doJSON(e.assert, e.router, http.MethodPost, "/threads", CreateThreadParams{
		Type: models.BoardThreadTypeDiscussion, Title: "Pics", Body: "op",
	}, &thread)
	require.Equal(e.t, http.StatusCreated, code)
	require.Len(e.t, thread.Posts, 1)
	return &thread
}

func (e *imageEnv) createReply(threadID uint) *models.BoardPost {
	var reply models.BoardPost
	code := doJSON(e.assert, e.router, http.MethodPost, fmt.Sprintf("/threads/%d/replies", threadID), CreateReplyParams{Content: "reply"}, &reply)
	require.Equal(e.t, http.StatusCreated, code)
	return &reply
}

func (e *imageEnv) upload(router *gin.Engine, postID uint, data []byte) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "../../evil.png")
	require.NoError(e.t, err)
	_, err = part.Write(data)
	require.NoError(e.t, err)
	require.NoError(e.t, mw.Close())

	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/posts/%d/images", postID), &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func (e *imageEnv) mustUpload(postID uint, data []byte) *models.BoardPostImage {
	w := e.upload(e.router, postID, data)
	require.Equal(e.t, http.StatusCreated, w.Code, w.Body.String())
	var image models.BoardPostImage
	require.NoError(e.t, json.Unmarshal(utils.GetHTTPDataResp(e.assert, w.Body.Bytes()).Data, &image))
	return &image
}

func (e *imageEnv) bytes(router *gin.Engine, imageID uint) *httptest.ResponseRecorder {
	w, err := utils.DoHTTPReq(router, http.MethodGet, fmt.Sprintf("/pic/board/%d.jpg", imageID), nil)
	require.NoError(e.t, err)
	return w
}

func (e *imageEnv) files() []string {
	files, err := filepath.Glob(filepath.Join(e.cfg.PictureLocalPath, "board", "*"))
	require.NoError(e.t, err)
	return files
}

func testJPEG(t *testing.T) []byte {
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, utils.CreateTestImage(60, 40), nil))
	return buf.Bytes()
}

func TestBoard_ImageUploadMetadataAndBytes(t *testing.T) {
	e := setupImages(t)
	loggedOut := e.routerFor(0, auth.ScopeBulletin)
	thread, plain := e.createThread(), e.createThread()
	reply := e.createReply(thread.ID)

	source := utils.CreateTestJPEGWithExif(t, utils.CreateTestImage(60, 40), 6)
	require.Contains(t, string(source), utils.TestExifMarker)
	first := e.mustUpload(thread.Posts[0].ID, source)
	second := e.mustUpload(thread.Posts[0].ID, testJPEG(t))
	replyImage := e.mustUpload(reply.ID, testJPEG(t))
	e.assert.Equal(40, first.Width)
	e.assert.Equal(60, first.Height)

	w := e.bytes(e.router, first.ID)
	e.assert.Equal(http.StatusOK, w.Code)
	e.assert.Equal("image/jpeg", w.Header().Get("Content-Type"))
	e.assert.NotContains(w.Body.String(), utils.TestExifMarker)
	e.assert.NotContains(w.Body.String(), "Exif")
	stored, err := jpeg.DecodeConfig(w.Body)
	e.assert.NoError(err)
	e.assert.Equal(40, stored.Width)
	e.assert.Equal(60, stored.Height)
	e.assert.Equal(http.StatusForbidden, e.bytes(loggedOut, first.ID).Code)

	for _, query := range []string{"", "?preload[]=posts"} {
		var got models.BoardThread
		doJSON(e.assert, loggedOut, http.MethodGet, fmt.Sprintf("/threads/%d%s", thread.ID, query), nil, &got)
		e.assert.Equal(2, got.ImageCount)
		require.Len(t, got.Posts, 2)
		require.Len(t, got.Posts[0].Images, 2)
		e.assert.Equal(first.ID, got.Posts[0].Images[0].ID)
		e.assert.Equal(40, got.Posts[0].Images[0].Width)
		e.assert.Equal(second.ID, got.Posts[0].Images[1].ID)
		require.Len(t, got.Posts[1].Images, 1)
		e.assert.Equal(replyImage.ID, got.Posts[1].Images[0].ID)
	}

	for _, query := range []string{"", "?preload[]=user"} {
		var list []*models.BoardThread
		doJSON(e.assert, loggedOut, http.MethodGet, "/threads"+query, nil, &list)
		counts := map[uint]int{}
		for _, th := range list {
			counts[th.ID] = th.ImageCount
		}
		e.assert.Equal(map[uint]int{thread.ID: 2, plain.ID: 0}, counts)
	}
}

func TestBoard_ImageUploadPermissions(t *testing.T) {
	e := setupImages(t)
	other := models.User{Type: models.UserTypeStudent, UnixID: "other", Name: "Other"}
	require.NoError(t, e.db.Create(&other).Error)
	postID := e.createThread().Posts[0].ID

	utils.CheckRespError(e.assert, e.upload(e.routerFor(other.ID, writerScopes()...), postID, testJPEG(t)), lib.ErrorMustBeSelf)
	utils.CheckRespError(e.assert, e.upload(e.routerFor(other.ID, writerScopes(auth.ScopeAdminAll)...), postID, testJPEG(t)), lib.ErrorMustBeSelf)
	utils.CheckRespError(e.assert, e.upload(e.routerFor(e.author.ID, auth.ScopeBulletin, auth.ScopeUsers), postID, testJPEG(t)), lib.ErrorNoScopeAuthorization)
	utils.CheckRespError(e.assert, e.upload(e.router, postID+100, testJPEG(t)), lib.ErrorBoardPostNotFound)
	e.assert.Empty(e.files())
}

func TestBoard_ImageUploadLimits(t *testing.T) {
	e := setupImages(t)
	postID := e.createThread().Posts[0].ID

	var wide bytes.Buffer
	require.NoError(t, jpeg.Encode(&wide, utils.CreateTestImage(12001, 1), nil))
	utils.CheckRespError(e.assert, e.upload(e.router, postID, []byte("not an image")), lib.ErrorBoardInvalidImage)
	utils.CheckRespError(e.assert, e.upload(e.router, postID, wide.Bytes()), lib.ErrorBoardImageDimensions)
	utils.CheckRespError(e.assert, e.upload(e.router, postID, append(testJPEG(t), make([]byte, 10<<20)...)), lib.ErrorBoardImageTooLarge)

	var ids []uint
	for i := 0; i < models.MaxBoardPostImages; i++ {
		ids = append(ids, e.mustUpload(postID, testJPEG(t)).ID)
	}
	utils.CheckRespError(e.assert, e.upload(e.router, postID, testJPEG(t)), lib.ErrorBoardTooManyImages)
	e.assert.Len(e.files(), models.MaxBoardPostImages)

	doJSON(e.assert, e.router, http.MethodDelete, fmt.Sprintf("/images/%d", ids[0]), nil, nil)
	e.mustUpload(postID, testJPEG(t))
}

func TestBoard_ImageStoreFailure(t *testing.T) {
	e := setupImages(t)
	postID := e.createThread().Posts[0].ID
	require.NoError(t, os.RemoveAll(filepath.Join(e.cfg.PictureLocalPath, "board")))

	utils.CheckRespError(e.assert, e.upload(e.router, postID, testJPEG(t)), lib.ErrorUnableToSavePicture)
	var count int
	e.assert.NoError(e.db.Unscoped().Model(&models.BoardPostImage{}).Count(&count).Error)
	e.assert.Equal(0, count)
}

func TestBoard_ImageDelete(t *testing.T) {
	e := setupImages(t)
	other := models.User{Type: models.UserTypeStudent, UnixID: "other", Name: "Other"}
	require.NoError(t, e.db.Create(&other).Error)
	otherRouter := e.routerFor(other.ID, writerScopes()...)
	adminRouter := e.routerFor(other.ID, writerScopes(auth.ScopeAdminAll)...)
	thread := e.createThread()

	for _, deleter := range []*gin.Engine{e.router, adminRouter} {
		image := e.mustUpload(thread.Posts[0].ID, testJPEG(t))
		url := fmt.Sprintf("/images/%d", image.ID)

		w, err := utils.DoHTTPReq(otherRouter, http.MethodDelete, url, nil)
		e.assert.NoError(err)
		utils.CheckRespError(e.assert, w, lib.ErrorMustBeSelf)
		e.assert.Equal(http.StatusOK, e.bytes(e.router, image.ID).Code)

		w, err = utils.DoHTTPReq(deleter, http.MethodDelete, url, nil)
		e.assert.NoError(err)
		e.assert.Equal(http.StatusOK, w.Code)
		e.assert.Equal(http.StatusNotFound, e.bytes(e.router, image.ID).Code)
		e.assert.Empty(e.files())

		w, err = utils.DoHTTPReq(deleter, http.MethodDelete, url, nil)
		e.assert.NoError(err)
		utils.CheckRespError(e.assert, w, lib.ErrorBoardImageNotFound)
	}

	var got models.BoardThread
	doJSON(e.assert, e.router, http.MethodGet, fmt.Sprintf("/threads/%d", thread.ID), nil, &got)
	e.assert.Equal(0, got.ImageCount)
	e.assert.Empty(got.Posts[0].Images)
}

func TestBoard_PostAndThreadDeleteRemoveImages(t *testing.T) {
	e := setupImages(t)
	keep := e.mustUpload(e.createThread().Posts[0].ID, testJPEG(t))

	for _, viaOP := range []bool{false, true} {
		thread := e.createThread()
		gone, kept := e.createReply(thread.ID), e.createReply(thread.ID)
		opImage := e.mustUpload(thread.Posts[0].ID, testJPEG(t))
		goneImage := e.mustUpload(gone.ID, testJPEG(t))
		keptImage := e.mustUpload(kept.ID, testJPEG(t))

		doJSON(e.assert, e.router, http.MethodDelete, fmt.Sprintf("/replies/%d", gone.ID), nil, nil)
		e.assert.Equal(http.StatusNotFound, e.bytes(e.router, goneImage.ID).Code)
		e.assert.Equal(http.StatusOK, e.bytes(e.router, keptImage.ID).Code)
		e.assert.Len(e.files(), 3)

		url := fmt.Sprintf("/threads/%d", thread.ID)
		if viaOP {
			url = fmt.Sprintf("/replies/%d", thread.Posts[0].ID)
		}
		doJSON(e.assert, e.router, http.MethodDelete, url, nil, nil)
		e.assert.Equal(http.StatusNotFound, e.bytes(e.router, opImage.ID).Code)
		e.assert.Equal(http.StatusNotFound, e.bytes(e.router, keptImage.ID).Code)
		e.assert.Len(e.files(), 1)
		utils.CheckRespError(e.assert, e.upload(e.router, thread.Posts[0].ID, testJPEG(t)), lib.ErrorBoardPostNotFound)
	}
	e.assert.Equal(http.StatusOK, e.bytes(e.router, keep.ID).Code)
}
