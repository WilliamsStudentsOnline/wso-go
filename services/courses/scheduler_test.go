package courses_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/WilliamsStudentsOnline/wso-go/lib/redis_util"
	. "github.com/WilliamsStudentsOnline/wso-go/services/courses"
	"github.com/stretchr/testify/require"
)

func TestSchedulerStateRoundTrip(t *testing.T) {
	require.NoError(t, ConfigureClient(redis_util.TestRedisAddr()))
	assert, env, student := seedMine(t)
	rc, err := redis_util.SetupClient(redis_util.TestRedisAddr(), "", redis_util.CoursesDatabaseID)
	require.NoError(t, err)
	key := redis_util.GetCourseSchedulerStateKey(student.ID)
	t.Cleanup(func() { _ = rc.Del(context.Background(), key) })
	_ = rc.Del(context.Background(), key)

	code, body := send(t, env, http.MethodGet, "/mine/scheduler", nil)
	require.Equal(t, http.StatusOK, code, string(body))
	var empty SchedulerStateResponse
	data(t, assert, body, &empty)
	assert.Nil(empty.State)
	assert.Nil(empty.UpdatedAt)

	state := json.RawMessage(`{"added":["CSCI;136"],"twelveHour":false}`)
	code, body = send(t, env, http.MethodPut, "/mine/scheduler", SchedulerStateRequest{State: state})
	require.Equal(t, http.StatusOK, code, string(body))

	code, body = send(t, env, http.MethodGet, "/mine/scheduler", nil)
	require.Equal(t, http.StatusOK, code, string(body))
	var saved SchedulerStateResponse
	data(t, assert, body, &saved)
	assert.JSONEq(string(state), string(saved.State))
	assert.NotNil(saved.UpdatedAt)
}

func TestSchedulerStateRejectsNonObject(t *testing.T) {
	require.NoError(t, ConfigureClient(redis_util.TestRedisAddr()))
	_, env, _ := seedMine(t)
	code, body := send(t, env, http.MethodPut, "/mine/scheduler", SchedulerStateRequest{State: json.RawMessage(`["CSCI;136"]`)})
	require.Equal(t, http.StatusBadRequest, code, string(body))
}
