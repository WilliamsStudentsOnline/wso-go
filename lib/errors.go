package lib

import (
	"fmt"
	"net/http"
)

type APIError struct {
	Code     int
	Message  string
	HTTPCode int
	Errors   []error
}

// Create a new API error. Default HTTP code is 400 Bad Request.
func NewAPIError(code int, message string) *APIError {
	return NewAPIErrorWithHTTP(code, http.StatusBadRequest, message)
}

// Create a new API error with a HTTP code.
func NewAPIErrorWithHTTP(code int, httpCode int, message string) *APIError {
	return &APIError{
		Code:     code,
		Message:  message,
		HTTPCode: httpCode,
	}
}

func (e *APIError) Error() string {
	return e.Message
}

// This may have multiple errors, so pass them.
func NewErrorRequestDataValidationFailed(errs []error) *APIError {
	return &APIError{
		Code:     ErrorRequestDataValidationFailed.Code,
		Message:  ErrorRequestDataValidationFailed.Message,
		HTTPCode: ErrorRequestDataValidationFailed.HTTPCode,
		Errors:   errs,
	}
}

// This may have multiple errors, so pass them.
func NewErrorMalformedRequestData(err error) *APIError {
	return &APIError{
		Code:     ErrorMalformedRequestData.Code,
		Message:  ErrorMalformedRequestData.Message,
		HTTPCode: ErrorMalformedRequestData.HTTPCode,
		Errors:   []error{err},
	}
}

func NewErrorInvalidSearchToken(err error) *APIError {
	errStr := err.Error()
	return &APIError{
		Code:     ErrorInvalidSearchToken.Code,
		Message:  fmt.Sprintf("invalid search token %q", errStr[len(errStr)-2]),
		HTTPCode: ErrorInvalidSearchToken.HTTPCode,
	}
}

func NewErrorUnknownSearchField(field string) *APIError {
	return &APIError{
		Code:     ErrorUnknownSearchField.Code,
		Message:  fmt.Sprintf("unknown search field %q", field),
		HTTPCode: ErrorUnknownSearchField.HTTPCode,
	}
}

func NewErrorInvalidSearchQuery(err error) *APIError {
	return &APIError{
		Code:     ErrorInvalidSearchQuery.Code,
		Message:  fmt.Sprintf("invalid search query %q", err.Error()),
		HTTPCode: ErrorInvalidSearchQuery.HTTPCode,
	}
}

var (
	// Standard HTTP error 0404
	ErrorRecordNotFound = NewAPIErrorWithHTTP(404, http.StatusNotFound, "record not found")
	// HTTP 500
	ErrorInternalServerError = NewAPIErrorWithHTTP(500, http.StatusInternalServerError, "internal server error")

	// 11** are general errors
	ErrorMalformedRequestData        = NewAPIErrorWithHTTP(1100, http.StatusBadRequest, "could not parse malformed request data")
	ErrorRequestDataValidationFailed = NewAPIErrorWithHTTP(1101, http.StatusBadRequest, "request data validation failed")
	ErrorInvalidSearchToken          = NewAPIErrorWithHTTP(1150, http.StatusBadRequest, "invalid search token")
	ErrorInvalidSearchQuery          = NewAPIErrorWithHTTP(1151, http.StatusBadRequest, "invalid search query")
	ErrorUnknownSearchField          = NewAPIErrorWithHTTP(1152, http.StatusBadRequest, "unknown search field")
	ErrorUnableToSavePicture         = NewAPIErrorWithHTTP(1160, http.StatusInternalServerError, "unable to save uploaded picture")
	ErrorUnableToDeletePicture       = NewAPIErrorWithHTTP(1161, http.StatusInternalServerError, "unable to delete uploaded picture")

	// 13** are authorization errors
	ErrorNoScopeAuthorization         = NewAPIErrorWithHTTP(1330, http.StatusForbidden, "no scope authorization")
	ErrorMustBeSelf                   = NewAPIErrorWithHTTP(1331, http.StatusForbidden, "must be self")
	ErrorAuthedUserNotFound           = NewAPIErrorWithHTTP(1332, http.StatusForbidden, "authenticated user not found")
	ErrorMissingIdentityCredentials   = NewAPIErrorWithHTTP(1351, http.StatusBadRequest, "missing identity credentials (unix id or password)")
	ErrorFailedIdentityAuthentication = NewAPIErrorWithHTTP(1352, http.StatusBadRequest, "failed to authenticate identity (incorrect unix id or password)")

	// 14** are user service errors
	ErrorUserMustBeStudent       = NewAPIError(1401, "user must be a student")
	ErrorUserCannotBePrefrosh    = NewAPIError(1402, "user cannot be prefrosh")
	ErrorUserNotVisible          = NewAPIError(1403, "user not visible")
	ErrorUserNotAtWilliams       = NewAPIError(1404, "user not at williams")
	ErrorUserIDNoParse           = NewAPIError(1405, "user id could not be parsed")
	ErrorInvalidUserTag          = NewAPIError(1406, "invalid user tag")
	ErrorUserInvalidCampusStatus = NewAPIError(1407, "user campus status is invalid")
	ErrorUserTagAlreadyExists    = NewAPIError(1408, "tag already exists")
	ErrorUserTagNameRequired     = NewAPIError(1409, "tag name is required")

	// 15** are factrak errors
	// Create/Update errors
	ErrorSurveyMissingCourseParams = NewAPIError(1531, "missing course parameters in create data: courseID or (areaOfStudyAbbreviation and courseNumber)")
	ErrorSurveyCommentTooSmall     = NewAPIError(1532, "comment must be 100 characters or more")
	ErrorSurveyStudentNotFound     = NewAPIError(1533, "user must be a student and could not be found")
	ErrorSurveyProfessorNotFound   = NewAPIError(1534, "passed professor must be a professor and could not be found")
	ErrorSurveyCourseNotFound      = NewAPIError(1535, "passed course could not be found")
	ErrorSurveyAreaOfStudyNotFound = NewAPIError(1536, "passed area of study could not be found")
	ErrorSurveyAlreadyExists       = NewAPIError(1537, "survey already exists with passed user ID, professor ID, and course ID")
	ErrorSurveyCourseSemesterBad   = NewAPIError(1538, "survey course semester has an incorrect year or season")
	ErrorSurveyCourseFormatBad     = NewAPIError(1539, "survey course format is invalid")
	ErrorSurveyCourseYearFuture    = NewAPIError(1540, "survey course year is in the future")
	ErrorSurveySectionNotFound     = NewAPIError(1541, "no offered catalog section with that term and class number")
	ErrorSurveySectionProfessor    = NewAPIError(1542, "professor did not teach that section")
	// Agreement errors
	ErrorSurveyAgreementNotFound      = NewAPIErrorWithHTTP(1551, http.StatusNotFound, "survey agreement could not be found")
	ErrorSurveyAgreementAlreadyExists = NewAPIError(1552, "survey agreement already exists for this user and survey")
	ErrorSurveyAgreementNoSelf        = NewAPIError(1553, "cannot create survey agreement with your own survey")
	// Deficit exemption errors
	ErrorDeficitExemptionExists        = NewAPIErrorWithHTTP(1560, http.StatusConflict, "a deficit exemption was already requested for this semester")
	ErrorDeficitExemptionReasonInvalid = NewAPIError(1561, "reason is required and must be 1000 characters or fewer")
	// Ranking errors
	ErrorInvalidRankingMetric = NewAPIErrorWithHTTP(1570, http.StatusBadRequest, "cannot rank by this metric")

	// 16** are dormtrak errors
	// Create/Update errors
	ErrorReviewStudentNotFound = NewAPIError(1633, "user must be a student and could not be found")
	ErrorReviewMissingDorm     = NewAPIError(1634, "user is missing dorm field")
	ErrorReviewDormNotOwner    = NewAPIError(1635, "user does not own this dorm room")
	ErrorReviewAlreadyExists   = NewAPIError(1636, "review already exists with passed user ID and dorm room ID")
	ErrorDormtrakTooManyPhotos = NewAPIErrorWithHTTP(1640, http.StatusBadRequest, "too many photos already uploaded to this review")

	// 17** are ephcatch errors
	ErrorEphcatchLikeNoSelf    = NewAPIError(1730, "cannot ephcatch-like yourself")
	ErrorEphcatcherNotFound    = NewAPIError(1731, "ephcatcher could not be found")
	ErrorEphcatchAlreadyExists = NewAPIError(1732, "ephcatch already exists with user ID and passed ephcatcher ID")
	ErrorEphcatchDoesNotExist  = NewAPIError(1733, "ephcatch does not exist with user ID and passed ephcatcher ID")

	// 18** are bulletin errors
	ErrorBulletinInvalidDates   = NewAPIError(1830, "start date cannot be after end date")
	ErrorBulletinInvalidType    = NewAPIError(1831, "invalid bulletin type")
	ErrorBulletinRideDateInPast = NewAPIError(1841, "date cannot be in past")
	ErrorDiscussionNotFound     = NewAPIErrorWithHTTP(1850, http.StatusNotFound, "discussion cannot be found")

	// 19** are ephmatch errors
	ErrorEphmatchDeprecated = NewAPIErrorWithHTTP(1900, http.StatusGone, "ephmatch api is deprecated")

	// 20** are notification errors
	ErrorNotificationInvalidTokenType = NewAPIError(2030, "notification token type is invalid")
	ErrorNotificationEmptyToken       = NewAPIError(2031, "notification token is empty")

	// 21** are Goodrich errors
	ErrorGoodrichInvalidPaymentMethod = NewAPIError(2130, "goodrich payment method is invalid")
	ErrorGoodrichTimeSlotInvalid      = NewAPIError(2131, "goodrich time slot is not valid")
	ErrorGoodrichMissingWilliamsID    = NewAPIError(2132, "missing williams id number for payment swipe or points")
	ErrorGoodrichUnknownMenuItem      = NewAPIError(2133, "unknown menu item in order")
	ErrorGoodrichUnavailableMenuItem  = NewAPIError(2134, "unavailable menu item in order")
	ErrorGoodrichTimeBadDay           = NewAPIError(2135, "goodrich time is on wrong day")
	ErrorGoodrichTimeFilled           = NewAPIError(2136, "goodrich time is filled")
	ErrorGoodrichComboDealInvalid     = NewAPIError(2137, "cannot get combo pricing with this selection of items")
	ErrorGoodrichSwipeMaxedOut        = NewAPIError(2138, "cannot use a swipe on more than $5")
	ErrorGoodrichOrderNoItems         = NewAPIError(2139, "order has no items")
	ErrorGoodrichDateClosed           = NewAPIError(2140, "goodrich closed on this date")
	ErrorGoodrichOutOfMenuItem        = NewAPIError(2141, "out of a menu item in order")
	ErrorGoodrichInvalidOrderStatus   = NewAPIError(2150, "goodrich order status is invalid")
	ErrorGoodrichNoTimesAvailable     = NewAPIError(2170, "goodrich has no time slots available")
	ErrorGoodrichNoLeasesAvailable    = NewAPIError(2171, "cannot acquire a lease as no leases available")
	ErrorGoodrichLeaseMissing         = NewAPIError(2172, "goodrich lease missing: reload this page and try again")
	ErrorGoodrichLeaseExpired         = NewAPIError(2173, "goodrich order lease has expired")

	// 22** are Booktrak errors
	ErrorBookListingInvalidCondition = NewAPIError(2232, "passed condition is invalid")

	ErrorBookNotFound               = NewAPIError(2250, "passed book could not be found")
	ErrorBookNotFoundByISBN         = NewAPIError(2251, "could not find by book by ISBN")
	ErrorBookDoesNotMatchOnlineData = NewAPIError(2252, "book does not match online data")
	ErrorBookCourseNotFound         = NewAPIError(2253, "passed courses don't all exist")

	// 23** are errors for Redis-based services
	ErrorRedisClientNotConfigured = NewAPIError(2300, "redis client not configured, is redis running locally?")
	ErrorBannerUnmarshal          = NewAPIError(2320, "unable to unmarshal banner from redis")

	// 24** are errors for the moderator console
	ErrorModeratorTaskInvalidType       = NewAPIError(2400, "invalid task type")
	ErrorModeratorTaskInvalidResolution = NewAPIError(2401, "invalid task resolution")
	ErrorModeratorTaskNoOpenTasks       = NewAPIErrorWithHTTP(2402, http.StatusNotFound, "no open tasks for this subject")
	ErrorModeratorTaskSubjectGone       = NewAPIErrorWithHTTP(2403, http.StatusConflict, "task subject is already gone")
	ErrorModeratorTaskInvalidReference  = NewAPIError(2404, "invalid or incomplete task reference parameters")
	ErrorModeratorTaskTagRequestLimit   = NewAPIError(2405, "too many open user tag task requests")
	ErrorModeratorTaskTagRequestOpen    = NewAPIError(2406, "open tag request already exists for this name")
	ErrorModeratorTaskFactrakFlagOpen   = NewAPIError(2407, "open factrak flag already exists for this survey")

	// board
	ErrorBoardInvalidType             = NewAPIError(2408, "invalid board thread type")
	ErrorBoardInvalidDates            = NewAPIError(2409, "startsAt cannot be after endsAt")
	ErrorBoardRepliesDisabled         = NewAPIErrorWithHTTP(2410, http.StatusForbidden, "replies are disabled on this thread")
	ErrorBoardRideInformationRequired = NewAPIError(2411, "ride threads require offeringRide, source, and destination")
	ErrorBoardTypeImmutable           = NewAPIError(2412, "thread type cannot be changed")
	ErrorBoardThreadNotFound          = NewAPIErrorWithHTTP(2413, http.StatusNotFound, "board thread cannot be found")
	ErrorBoardPostNotFound            = NewAPIErrorWithHTTP(2414, http.StatusNotFound, "board post cannot be found")
	ErrorBoardCannotFlagSelf          = NewAPIErrorWithHTTP(2415, http.StatusForbidden, "cannot flag your own content")
	ErrorBoardPollNotAllowed          = NewAPIError(2419, "only discussions can have a poll")
	ErrorBoardInvalidPoll             = NewAPIError(2420, "polls need 2 to 4 unique, non-empty options of at most 255 characters and any close time must be in the future")
	ErrorBoardPollNotFound            = NewAPIErrorWithHTTP(2421, http.StatusNotFound, "board poll cannot be found")
	ErrorBoardPollClosed              = NewAPIErrorWithHTTP(2422, http.StatusForbidden, "poll is closed")
	ErrorBoardInvalidPollOption       = NewAPIError(2423, "option does not belong to this poll")
	ErrorBoardIntentRequired          = NewAPIError(2424, "exchanges need selling, looking, or trading; lost and found needs lost or found")
	ErrorBoardIntentNotAllowed        = NewAPIError(2425, "only exchanges and lost and found posts can have an intent")
	ErrorBoardBookNotAllowed          = NewAPIError(2426, "only exchanges can have a book")
	ErrorBoardInvalidBook             = NewAPIError(2427, "book needs a valid ISBN and condition")
	ErrorBoardBookNotFound            = NewAPIErrorWithHTTP(2428, http.StatusNotFound, "no book found for that ISBN")
	ErrorBoardBookSearchRateLimited   = NewAPIErrorWithHTTP(2429, http.StatusTooManyRequests, "too many book searches, try again soon")
	ErrorBoardBookSearchUnavailable   = NewAPIErrorWithHTTP(2430, http.StatusBadGateway, "book search is unavailable right now")
	ErrorBoardInvalidImage            = NewAPIError(2431, "image must be a valid JPEG, PNG, WebP, or GIF")
	ErrorBoardImageTooLarge           = NewAPIErrorWithHTTP(2432, http.StatusRequestEntityTooLarge, "image upload must be at most 10 MB")
	ErrorBoardImageDimensions         = NewAPIError(2433, "image must be at most 12000 pixels per side and 25 megapixels")
	ErrorBoardTooManyImages           = NewAPIError(2434, "posts can have at most 4 images")
	ErrorBoardImageNotFound           = NewAPIErrorWithHTTP(2435, http.StatusNotFound, "board image cannot be found")

	// user photo flags
	ErrorUserPhotoNotFound      = NewAPIErrorWithHTTP(2416, http.StatusNotFound, "user has no profile photo")
	ErrorUserPhotoFlagOpen      = NewAPIError(2417, "open flag already exists for this photo")
	ErrorUserCannotFlagOwnPhoto = NewAPIErrorWithHTTP(2418, http.StatusForbidden, "cannot flag your own photo")

	// 25** are admin job errors
	ErrorJobDisabled = NewAPIErrorWithHTTP(2500, http.StatusConflict, "job is disabled")

	// 26** are admin user errors
	ErrorAdminUserAccessLocked = NewAPIErrorWithHTTP(2600, http.StatusForbidden, "admin users' access cannot be changed")

	// 27** are WCFM errors
	ErrorWCFMUnavailable = NewAPIErrorWithHTTP(2700, http.StatusBadGateway, "unable to load WCFM data from spinitron")

	// 28** are My courses errors
	ErrorMyCourseHasReview    = NewAPIErrorWithHTTP(2800, http.StatusConflict, "delete your review of this course before removing it")
	ErrorMyCourseSection      = NewAPIErrorWithHTTP(2801, http.StatusBadRequest, "section is not part of this course in that term")
	ErrorMyCourseNeedsTerm    = NewAPIErrorWithHTTP(2802, http.StatusBadRequest, "sections need a term (strm)")
	ErrorTranscriptUnreadable = NewAPIErrorWithHTTP(2820, http.StatusBadRequest, "couldn't read that PDF: upload a one-page Williams academic progress report or internal transcript")
	ErrorReviewTermNotStarted = NewAPIErrorWithHTTP(2830, http.StatusBadRequest, "courses can be reviewed once their term has started")
	ErrorReviewOtherCourse    = NewAPIErrorWithHTTP(2831, http.StatusBadRequest, "a review can only be linked to a section of its own course")
	ErrorSchedulerUnavailable = NewAPIErrorWithHTTP(2840, http.StatusServiceUnavailable, "saved schedules are unavailable right now")
	ErrorSchedulerTooLarge    = NewAPIErrorWithHTTP(2841, http.StatusRequestEntityTooLarge, "saved schedule is too large")
)
