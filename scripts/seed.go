// Package main provides a seed script to populate Redis with sample user data.
//
// Usage:
//
//	go run scripts/seed.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/method-tracker-api/internal/config"
	"github.com/method-tracker-api/internal/models"
	pkgredis "github.com/method-tracker-api/pkg/redis"
	goredis "github.com/redis/go-redis/v9"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx := context.Background()
	opts := pkgredis.DefaultOptions(cfg.RedisAddr(), cfg.RedisPassword, cfg.RedisDB)
	client, err := pkgredis.NewClient(ctx, opts)
	if err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}
	defer client.Close()

	users := []models.User{
		{ID: uuid.New().String(), Name: "Alice Johnson", Email: "alice@example.com", CreatedAt: time.Now().UTC()},
		{ID: uuid.New().String(), Name: "Bob Smith", Email: "bob@example.com", CreatedAt: time.Now().UTC()},
		{ID: uuid.New().String(), Name: "Charlie Brown", Email: "charlie@example.com", CreatedAt: time.Now().UTC()},
	}

	for _, user := range users {
		data, _ := json.Marshal(user)
		key := "user:" + user.ID

		pipe := client.RDB.TxPipeline()
		pipe.Set(ctx, key, data, 0)
		pipe.SAdd(ctx, "users", user.ID)

		if _, err := pipe.Exec(ctx); err != nil {
			log.Fatalf("failed to seed user %s: %v", user.Name, err)
		}

		fmt.Printf("seeded user: %s (%s)\n", user.Name, user.ID)
	}

	// Verify
	count, _ := client.RDB.SCard(ctx, "users").Result()
	fmt.Printf("\ntotal users in Redis: %d\n", count)

	// Show a sample tracking entry
	sampleEntry := map[string]interface{}{
		"endpoint":    "/users",
		"method":      "GET",
		"status_code": 200,
		"duration_ms": 18,
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
		"request_id":  uuid.New().String(),
	}

	client.RDB.XAdd(ctx, &goredis.XAddArgs{
		Stream: "tracking:requests",
		Values: sampleEntry,
	})

	fmt.Println("seeded sample tracking entry")
	fmt.Println("\nseeding complete!")
}
