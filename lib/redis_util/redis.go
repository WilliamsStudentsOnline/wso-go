package redis_util

import (
	"context"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const DefaultRedisAddr = "127.0.0.1:6379"

var ErrRedisClientNotConfigured error = errors.New("no redis client configured")

type RedisClient struct {
	rdb                  *redis.Client
	configuredForTesting bool
}

func SetupClient(url string, password string, databaseID int) (*RedisClient, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     url,
		Password: password,
		DB:       databaseID,
	})

	if err := rdb.Ping(context.TODO()).Err(); err != nil {
		return nil, err
	}

	client := RedisClient{
		rdb:                  rdb,
		configuredForTesting: false,
	}

	if databaseID == TestDatabaseID {
		client.configuredForTesting = true
	}

	return &client, nil
}

// Connect to a Redis database for testing
func SetupRedisClientForTest() (*RedisClient, error) {
	return SetupClient(TestRedisAddr(), "", TestDatabaseID)
}

func TestRedisAddr() string {
	if addr := os.Getenv("WSO_TEST_REDIS_ADDR"); addr != "" {
		return addr
	}
	return DefaultRedisAddr
}

// Wrappers for Get/Set
func (client *RedisClient) Get(ctx context.Context, key string) (interface{}, error) {
	if client == nil {
		return nil, ErrRedisClientNotConfigured
	}
	return client.rdb.Get(ctx, key).Result()
}

func (client *RedisClient) Set(ctx context.Context, key string, value interface{}) error {
	if client == nil {
		return ErrRedisClientNotConfigured
	}
	return client.rdb.Set(ctx, key, value, 0).Err()
}

func (client *RedisClient) SetWithExpiration(ctx context.Context, key string, value interface{}, duration time.Duration) error {
	if client == nil {
		return ErrRedisClientNotConfigured
	}
	return client.rdb.Set(ctx, key, value, duration).Err()
}

func (client *RedisClient) Del(ctx context.Context, keys ...string) error {
	if client == nil {
		return ErrRedisClientNotConfigured
	}
	return client.rdb.Del(ctx, keys...).Err()
}

// IncrWithExpiration increments key, setting ttl when the key is new
func (client *RedisClient) IncrWithExpiration(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	if client == nil {
		return 0, ErrRedisClientNotConfigured
	}
	n, err := client.rdb.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		if err := client.rdb.Expire(ctx, key, ttl).Err(); err != nil {
			return n, err
		}
	}
	return n, nil
}

// Wrappers for sets
func (client *RedisClient) SAdd(ctx context.Context, key string, members ...interface{}) error {
	if client == nil {
		return ErrRedisClientNotConfigured
	}
	return client.rdb.SAdd(ctx, key, members...).Err()
}

func (client *RedisClient) SRem(ctx context.Context, key string, members ...interface{}) error {
	if client == nil {
		return ErrRedisClientNotConfigured
	}
	return client.rdb.SRem(ctx, key, members...).Err()
}

func (client *RedisClient) SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	if client == nil {
		return false, ErrRedisClientNotConfigured
	}
	return client.rdb.SIsMember(ctx, key, member).Result()
}

func (client *RedisClient) SMembers(ctx context.Context, key string) ([]string, error) {
	if client == nil {
		return nil, ErrRedisClientNotConfigured
	}
	return client.rdb.SMembers(ctx, key).Result()
}

// Key formatting
func GetHomepageBannerKey() string {
	return "homepage:banner"
}

func GetDisabledJobsKey() string {
	return "jobs:disabled"
}

func GetWCFMCacheKey(name string) string {
	return "wcfm:" + name
}

// bumped when the term's catalog changes
// dates are YYYY-MM-DD
type CourseTermDates struct {
	Start string   `json:"start"`
	End   string   `json:"end"`
	Skip  []string `json:"skip"` // weekdays without classes
}

func GetCourseTermDatesKey(strm int) string {
	return "courses:term-dates:" + strconv.Itoa(strm)
}

// classic Course Scheduler state, JSON written by the frontend
func GetCourseSchedulerStateKey(userID uint) string {
	return "courses:scheduler:" + strconv.FormatUint(uint64(userID), 10)
}

func GetCourseTermCatalogKey(strm int, withDescription bool, version int64) string {
	return "courses:term2:" + strconv.Itoa(strm) + ":desc=" + strconv.FormatBool(withDescription) + ":v" + strconv.FormatInt(version, 10)
}

func GetBoardBookQueryKey(query string, limit int) string {
	return "board:books:q:" + strconv.Itoa(limit) + ":" + query
}

func GetBoardBookISBNKey(isbn string) string {
	return "board:books:isbn:" + isbn
}

func GetBoardBookRateKey(userID uint, window string) string {
	return "board:books:rate:" + strconv.FormatUint(uint64(userID), 10) + ":" + window
}
