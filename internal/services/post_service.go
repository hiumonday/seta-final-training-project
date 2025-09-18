package services

import (
	"context"
	"errors"
	"go_service/internal/models"
	"go_service/internal/repositories"
	"go_service/pkg/elasticsearch"
	"go_service/pkg/redisclient"
	"log"
)

type IPostService interface {
	CreatePost(ctx context.Context, post *models.Post) (*models.Post, error)
	GetPostByID(ctx context.Context, id int) (*models.Post, error)
	UpdatePost(ctx context.Context, post *models.Post) (*models.Post, error)
	SearchPostsByTag(ctx context.Context, tag string) ([]models.Post, error)
	SearchPosts(ctx context.Context, query string) ([]models.Post, error)
	GetRelatedPosts(ctx context.Context, postTag []string, postID int, limit int) ([]models.Post, error)
}

type PostService struct {
	repo      repositories.IPostRepository
	postCache *redisclient.PostCache
	esClient  *elasticsearch.TypedClient
}

func NewPostService(repo repositories.IPostRepository, postCache *redisclient.PostCache, esClient *elasticsearch.TypedClient) *PostService {
	return &PostService{
		repo:      repo,
		postCache: postCache,
		esClient:  esClient,
	}
}

// CreatePost creates a new post with transaction and activity log
func (s *PostService) CreatePost(ctx context.Context, post *models.Post) (*models.Post, error) {
	// Start transaction
	tx := s.repo.(*repositories.PostRepository).DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Create activity log
	activityLog := &models.ActivityLog{
		Action: "new_post",
	}

	// Create post with log in transaction
	if err := s.repo.CreateWithLogTx(ctx, tx, post, activityLog); err != nil {
		tx.Rollback()
		return nil, err
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// Index in Elasticsearch (async)
	go func() {
		if s.esClient != nil {
			doc := &elasticsearch.PostDocument{
				ID:      post.ID,
				Title:   post.Title,
				Content: post.Content,
				Tags:    post.Tags,
			}
			s.esClient.IndexPost(doc)
		}
	}()

	return post, nil
}

// GetPostByID retrieves a post with cache-aside pattern
func (s *PostService) GetPostByID(ctx context.Context, id int) (*models.Post, error) {
	// Try cache first
	if s.postCache != nil {
		cachedPost, err := s.postCache.GetPost(ctx, id)
		log.Printf("Cached post: %v", cachedPost)
		if err == nil && cachedPost != nil {
			return cachedPost, nil
		}
		if err != nil {
			log.Printf("Redis error: %v", err)
		}
	}

	// Cache miss, get from database
	post, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Store in cache
	if s.postCache != nil {
		if err := s.postCache.StorePost(ctx, post); err != nil {
			log.Printf("Failed to store post in cache: %v", err)
		}
	}

	return post, nil
}

// UpdatePost updates a post and invalidates cache
func (s *PostService) UpdatePost(ctx context.Context, post *models.Post) (*models.Post, error) {
	// Update in database
	if err := s.repo.Update(ctx, post); err != nil {
		return nil, err
	}

	// Invalidate cache
	if s.postCache != nil {
		if err := s.postCache.InvalidatePost(ctx, post.ID); err != nil {
			log.Printf("Failed to invalidate post cache: %v", err)
		}
	}

	// Update in Elasticsearch (async, don't fail if this fails)
	go func() {
		if s.esClient != nil {
			doc := &elasticsearch.PostDocument{
				ID:      post.ID,
				Title:   post.Title,
				Content: post.Content,
				Tags:    post.Tags,
			}
			s.esClient.IndexPost(doc)
		}
	}()

	return post, nil
}

// SearchPostsByTag searches posts by tag using PostgreSQL GIN index
func (s *PostService) SearchPostsByTag(ctx context.Context, tag string) ([]models.Post, error) {
	return s.repo.SearchByTag(ctx, tag)
}

// SearchPosts searches posts using Elasticsearch
func (s *PostService) SearchPosts(ctx context.Context, query string) ([]models.Post, error) {
	if s.esClient == nil {
		return nil, errors.New("elasticsearch client not available")
	}

	// Search in Elasticsearch
	docs, err := s.esClient.SearchPosts(ctx, query)
	if err != nil {
		return nil, err
	}

	// Convert to models.Post
	posts := make([]models.Post, len(docs))
	for i, doc := range docs {
		// Get full post from database to include tags and timestamps
		post, err := s.repo.GetByID(ctx, doc.ID)
		if err != nil {
			log.Printf("Failed to get post %d from database: %v", doc.ID, err)
			continue
		}
		posts[i] = *post
	}

	return posts, nil
}

// GetRelatedPosts finds related posts based on tags
func (s *PostService) GetRelatedPosts(ctx context.Context, postTag []string, postID int, limit int) ([]models.Post, error) {
	// Search for related posts
	docs, err := s.esClient.SearchRelatedPosts(ctx, postTag, postID, limit)
	if err != nil {
		return nil, err
	}

	// Convert to models.Post
	posts := make([]models.Post, len(docs))
	for i, doc := range docs {
		// Get full post from database to include tags and timestamps
		post, err := s.GetPostByID(ctx, doc.ID)
		if err != nil {
			log.Printf("Failed to get related post %d from database: %v", doc.ID, err)
			continue
		}
		posts[i] = *post
	}

	return posts, nil
}
