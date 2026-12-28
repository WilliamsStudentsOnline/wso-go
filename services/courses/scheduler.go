package courses

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"

	"github.com/WilliamsStudentsOnline/wso-go/lib"
	"github.com/WilliamsStudentsOnline/wso-go/lib/redis_util"
	"github.com/WilliamsStudentsOnline/wso-go/services"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const maxSchedulerStateBytes = 64 << 10

type SchedulerStateRequest struct {
	State json.RawMessage `json:"state" binding:"required" swaggertype:"object"`
}

type SchedulerStateResponse struct {
	State     json.RawMessage `json:"state,omitempty" swaggertype:"object"` // absent until first save
	UpdatedAt *time.Time      `json:"updatedAt,omitempty"`
}

// GetSchedulerState godoc
// @Summary Get your classic scheduler state
// @Description Saved state of the classic Course Scheduler (added courses and view options)
// @ID getSchedulerState
// @Tags courses
// @Produce json
// @Success 200 {object} courses.SchedulerStateResponse
// @Failure 503 {object} services.BaseErrorResponse "2840: saved schedules are unavailable right now"
// @Security Bearer
// @Router /courses/mine/scheduler [get]
func (t *Controller) GetSchedulerState(c *gin.Context) {
	v, err := client.Get(c, redis_util.GetCourseSchedulerStateKey(services.GetUserID(c)))
	if errors.Is(err, redis.Nil) {
		t.RespondOK(c, SchedulerStateResponse{})
		return
	}
	if err != nil {
		t.RespondAPIError(c, lib.ErrorSchedulerUnavailable)
		return
	}
	value, _ := v.(string)
	var out SchedulerStateResponse
	if json.Unmarshal([]byte(value), &out) != nil {
		t.RespondOK(c, SchedulerStateResponse{})
		return
	}
	t.RespondOK(c, out)
}

// PutSchedulerState godoc
// @Summary Save your classic scheduler state
// @Description Replaces the saved state of the classic Course Scheduler
// @ID putSchedulerState
// @Tags courses
// @Accept json
// @Produce json
// @Param body body courses.SchedulerStateRequest true "Scheduler state"
// @Success 200 {object} courses.SchedulerStateResponse
// @Failure 400 {object} services.BaseErrorResponse "1100: could not parse malformed request data; 1101: request data validation failed"
// @Failure 413 {object} services.BaseErrorResponse "2841: saved schedule is too large"
// @Failure 503 {object} services.BaseErrorResponse "2840: saved schedules are unavailable right now"
// @Security Bearer
// @Router /courses/mine/scheduler [put]
func (t *Controller) PutSchedulerState(c *gin.Context) {
	var req SchedulerStateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		t.RespondBadBind(c, err)
		return
	}
	if len(req.State) > maxSchedulerStateBytes {
		t.RespondAPIError(c, lib.ErrorSchedulerTooLarge)
		return
	}
	if !bytes.HasPrefix(bytes.TrimSpace(req.State), []byte("{")) {
		t.RespondAPIError(c, lib.ErrorRequestDataValidationFailed)
		return
	}
	now := time.Now().UTC().Truncate(time.Second)
	out := SchedulerStateResponse{State: req.State, UpdatedAt: &now}
	payload, err := json.Marshal(out)
	if err != nil {
		t.RespondError(c, err)
		return
	}
	if err := client.Set(c, redis_util.GetCourseSchedulerStateKey(services.GetUserID(c)), payload); err != nil {
		t.RespondAPIError(c, lib.ErrorSchedulerUnavailable)
		return
	}
	t.RespondOK(c, out)
}
