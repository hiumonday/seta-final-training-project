package redisclient

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"go_service/internal/models"

	"github.com/redis/go-redis/v9"
)

type PostCache struct {
	client *redis.Client
}

func NewPostCache(client *redis.Client) *PostCache {
	return &PostCache{
		client: client,
	}
}

func (pc *PostCache) GetPostKey(id int) string {
	return fmt.Sprintf("post:%d", id)
}

// GetPost retrieves a post from Redis cache
func (pc *PostCache) GetPost(ctx context.Context, id int) (*models.Post, error) {
	if pc.client == nil {
		return nil, fmt.Errorf("Redis client not initialized")
	}

	key := pc.GetPostKey(id)
	
	// Get post from Redis
	postJSON, err := pc.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			// Cache miss
			return nil, nil
		}
		return nil, err
	}

	// Unmarshal JSON to Post struct
	var post models.Post
	if err := json.Unmarshal([]byte(postJSON), &post); err != nil {
		return nil, fmt.Errorf("failed to unmarshal post from cache: %w", err)
	}

	return &post, nil
}

// StorePost stores a post in Redis with 5 minute TTL
func (pc *PostCache) StorePost(ctx context.Context, post *models.Post) error {
	if pc.client == nil {
		return fmt.Errorf("Redis client not initialized")
	}

	key := pc.GetPostKey(post.ID)
	
	// Marshal Post to JSON
	postJSON, err := json.Marshal(post)
	if err != nil {
		return fmt.Errorf("failed to marshal post: %w", err)
	}

	// Store with 5 minute TTL
	return pc.client.Set(ctx, key, postJSON, 5*time.Minute).Err()
}

// InvalidatePost removes a post from Redis cache
func (pc *PostCache) InvalidatePost(ctx context.Context, id int) error {
	if pc.client == nil {
		return fmt.Errorf("Redis client not initialized")
	}

	key := pc.GetPostKey(id)
	return pc.client.Del(ctx, key).Err()
}
