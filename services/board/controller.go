package board

import (
	"github.com/WilliamsStudentsOnline/wso-go/config"
	"github.com/WilliamsStudentsOnline/wso-go/lib/auth"
	"github.com/WilliamsStudentsOnline/wso-go/lib/pictures"
	"github.com/WilliamsStudentsOnline/wso-go/lib/redis_util"
	"github.com/WilliamsStudentsOnline/wso-go/models"
	"github.com/WilliamsStudentsOnline/wso-go/sanitize"
	"github.com/WilliamsStudentsOnline/wso-go/services"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/gorm"
	"go.uber.org/zap"
)

type Controller struct {
	services.BaseController
	threadModel        *models.BoardThreadModel
	postModel          *models.BoardPostModel
	pollModel          *models.BoardPollModel
	userModel          *models.UserModel
	moderatorTaskModel *models.ModeratorTaskModel
	bookModel          *models.BookModel
	books              bookSource
	cache              *redis_util.Lazy
	imageModel         *models.BoardPostImageModel
	pictureBackend     pictures.PictureBackend
}

func NewController(db *gorm.DB, cfg *config.Config, log *zap.SugaredLogger) *Controller {
	pb, err := pictures.NewPictureBackend(cfg, log)
	if err != nil {
		log.Error(err)
		log.Warn("Using picture backend none")
		pb = pictures.NewPictureBackendDummy()
	}

	var books bookSource
	apiKey := ""
	if cfg != nil && cfg.Secrets != nil {
		apiKey = cfg.Secrets.GoogleBooksAPIKey
	}
	if g, err := newBookSource(apiKey); err != nil {
		log.Warnw("google books unavailable", "err", err)
	} else {
		books = g
	}
	redisAddr := ""
	if cfg != nil {
		redisAddr = cfg.RedisAddr
	}
	return &Controller{
		BaseController:     services.BaseController{Log: log},
		bookModel:          models.NewBookModel(db, log),
		books:              books,
		cache:              redis_util.NewLazy(redisAddr, redis_util.BoardDatabaseID),
		threadModel:        models.NewBoardThreadModel(db, log),
		postModel:          models.NewBoardPostModel(db, log),
		pollModel:          models.NewBoardPollModel(db, log),
		userModel:          models.NewUserModel(db, log),
		moderatorTaskModel: models.NewModeratorTaskModel(db, log),
		imageModel:         models.NewBoardPostImageModel(db, log),
		pictureBackend:     pb,
	}
}

func hasUserAuth(c *gin.Context) bool {
	return auth.HasScope(c, auth.ScopeUsers, auth.ScopeAdminAll)
}

func isAdmin(c *gin.Context) bool {
	return auth.HasScope(c, auth.ScopeAdminAll)
}

func sanitizeThread(c *gin.Context, t *models.BoardThread) {
	if t == nil {
		return
	}
	if hasUserAuth(c) {
		sanitize.User(t.User, c)
	} else {
		t.User = nil
		t.ExUserName = ""
	}
	sanitizePosts(c, t.Posts)
}

func sanitizeThreads(c *gin.Context, threads []*models.BoardThread) {
	for _, t := range threads {
		sanitizeThread(c, t)
	}
}

func sanitizePosts(c *gin.Context, posts []*models.BoardPost) {
	userAuth := hasUserAuth(c)
	for _, p := range posts {
		if p == nil {
			continue
		}
		if userAuth {
			sanitize.User(p.User, c)
		} else {
			p.User = nil
			p.ExUserName = ""
		}
	}
}

func canMutate(c *gin.Context, ownerID uint) bool {
	return services.GetUserID(c) == ownerID || isAdmin(c)
}
