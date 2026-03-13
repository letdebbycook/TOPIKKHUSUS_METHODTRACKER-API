package repository

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/method-tracker-api/internal/models"
	"github.com/method-tracker-api/pkg/redis"
	goredis "github.com/redis/go-redis/v9"
)

const (
	trackingStreamKey = "tracking:requests"
)

// TrackingRepository defines the contract for tracking data persistence.
type TrackingRepository interface {
	Store(ctx context.Context, entry *models.TrackingEntry) error
	GetRecent(ctx context.Context, count int64) ([]*models.TrackingEntry, error)
}

// redisTrackingRepository is the Redis Stream-backed implementation.
type redisTrackingRepository struct {
	client *redis.Client
}

// NewTrackingRepository creates a new Redis Stream-backed TrackingRepository.
func NewTrackingRepository(client *redis.Client) TrackingRepository {
	return &redisTrackingRepository{client: client}
}

func (r *redisTrackingRepository) Store(ctx context.Context, entry *models.TrackingEntry) error {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	values := map[string]interface{}{
		"endpoint":    entry.Endpoint,
		"method":      entry.Method,
		"status_code": entry.StatusCode,
		"duration_ms": entry.DurationMs,
		"timestamp":   entry.Timestamp.Format(time.RFC3339),
		"request_id":  entry.RequestID,
	}

	err := r.client.RDB.XAdd(ctx, &goredis.XAddArgs{
		Stream: trackingStreamKey,
		Values: values,
	}).Err()

	if err != nil {
		return fmt.Errorf("failed to store tracking entry: %w", err)
	}

	return nil
}

func (r *redisTrackingRepository) GetRecent(ctx context.Context, count int64) ([]*models.TrackingEntry, error) {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	msgs, err := r.client.RDB.XRevRangeN(ctx, trackingStreamKey, "+", "-", count).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to read tracking stream: %w", err)
	}

	entries := make([]*models.TrackingEntry, 0, len(msgs))

	for _, msg := range msgs {
		ts, _ := time.Parse(time.RFC3339, msg.Values["timestamp"].(string))
		sc, _ := strconv.Atoi(fmt.Sprintf("%v", msg.Values["status_code"]))
		dm, _ := strconv.ParseInt(fmt.Sprintf("%v", msg.Values["duration_ms"]), 10, 64)

		entry := &models.TrackingEntry{
			Endpoint:   fmt.Sprintf("%v", msg.Values["endpoint"]),
			Method:     fmt.Sprintf("%v", msg.Values["method"]),
			StatusCode: sc,
			DurationMs: dm,
			Timestamp:  ts,
			RequestID:  fmt.Sprintf("%v", msg.Values["request_id"]),
		}
		entries = append(entries, entry)
	}

	return entries, nil
}
