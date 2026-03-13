package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/method-tracker-api/internal/models"
	"github.com/method-tracker-api/pkg/redis"
	goredis "github.com/redis/go-redis/v9"
)

const (
	userKeyPrefix = "user:"
	userSetKey    = "users"
	redisTimeout  = 3 * time.Second
)

// UserRepository defines the contract for user persistence operations.
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id string) (*models.User, error)
	GetAll(ctx context.Context) ([]*models.User, error)
	Delete(ctx context.Context, id string) error
}

// redisUserRepository is the Redis-backed implementation of UserRepository.
type redisUserRepository struct {
	client *redis.Client
}

// NewUserRepository creates a new Redis-backed UserRepository.
func NewUserRepository(client *redis.Client) UserRepository {
	return &redisUserRepository{client: client}
}

func (r *redisUserRepository) Create(ctx context.Context, user *models.User) error {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	data, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	key := userKeyPrefix + user.ID

	pipe := r.client.RDB.TxPipeline()
	pipe.Set(ctx, key, data, 0)
	pipe.SAdd(ctx, userSetKey, user.ID)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to store user: %w", err)
	}

	return nil
}

func (r *redisUserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	key := userKeyPrefix + id

	data, err := r.client.RDB.Get(ctx, key).Bytes()
	if err != nil {
		if err == goredis.Nil {
			return nil, nil // not found
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	var user models.User
	if err := json.Unmarshal(data, &user); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	return &user, nil
}

func (r *redisUserRepository) GetAll(ctx context.Context) ([]*models.User, error) {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	ids, err := r.client.RDB.SMembers(ctx, userSetKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user IDs: %w", err)
	}

	users := make([]*models.User, 0, len(ids))

	for _, id := range ids {
		key := userKeyPrefix + id
		data, err := r.client.RDB.Get(ctx, key).Bytes()
		if err != nil {
			if err == goredis.Nil {
				continue // skip missing entries
			}
			return nil, fmt.Errorf("failed to get user %s: %w", id, err)
		}

		var user models.User
		if err := json.Unmarshal(data, &user); err != nil {
			return nil, fmt.Errorf("failed to unmarshal user %s: %w", id, err)
		}
		users = append(users, &user)
	}

	return users, nil
}

func (r *redisUserRepository) Delete(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, redisTimeout)
	defer cancel()

	key := userKeyPrefix + id

	pipe := r.client.RDB.TxPipeline()
	pipe.Del(ctx, key)
	pipe.SRem(ctx, userSetKey, id)

	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}
