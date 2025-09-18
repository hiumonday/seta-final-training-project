package handlers

import (
	"log"
	"net/http"
	"strconv"

	"go_service/internal/dto"
	"go_service/internal/models"
	"go_service/internal/services"
	"go_service/pkg/responses"

	"github.com/gin-gonic/gin"
)

type PostHandler struct {
	service services.IPostService
}

func NewPostHandler(service services.IPostService) *PostHandler {
	return &PostHandler{
		service: service,
	}
}

// POST /posts - Create a new post
func (h *PostHandler) CreatePost(c *gin.Context) {
	var req dto.CreatePostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(c, http.StatusBadRequest, err, "Invalid request format")
		return
	}

	post := &models.Post{
		Title:   req.Title,
		Content: req.Content,
		Tags:    req.Tags,
	}

	createdPost, err := h.service.CreatePost(c.Request.Context(), post)
	if err != nil {
		responses.Error(c, http.StatusInternalServerError, err, "Failed to create post")
		return
	}

	response := dto.PostResponse{
		ID:        createdPost.ID,
		Title:     createdPost.Title,
		Content:   createdPost.Content,
		Tags:      createdPost.Tags,
		CreatedAt: createdPost.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: createdPost.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	responses.JSON(c, http.StatusCreated, gin.H{
		"success": true,
		"message": "Post created successfully",
		"data":    response,
	})
}

// GET /posts/:id - Get post by ID with cache-aside pattern
func (h *PostHandler) GetPostByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	// Get main post
	post, err := h.service.GetPostByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	// get related posts
	relatedPosts, err := h.service.GetRelatedPosts(c.Request.Context(), post.Tags, id, 5)
	if err != nil {
		log.Printf("Failed to get related posts: %v", err)
		relatedPosts = []models.Post{} // Return empty slice if error
	}

	response := dto.PostDetailResponse{
		Post:         post,
		RelatedPosts: relatedPosts, // Related posts can be populated here if needed
	}

	c.JSON(http.StatusOK, response)
}

// PUT /posts/:id - Update a post
func (h *PostHandler) UpdatePost(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		responses.Error(c, http.StatusBadRequest, err, "Invalid post ID format")
		return
	}

	var req dto.UpdatePostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Error(c, http.StatusBadRequest, err, "Invalid request format")
		return
	}

	post := &models.Post{
		ID:      id,
		Title:   req.Title,
		Content: req.Content,
		Tags:    req.Tags,
	}

	updatedPost, err := h.service.UpdatePost(c.Request.Context(), post)
	if err != nil {
		responses.Error(c, http.StatusInternalServerError, err, "Failed to update post")
		return
	}

	response := dto.PostResponse{
		ID:        updatedPost.ID,
		Title:     updatedPost.Title,
		Content:   updatedPost.Content,
		Tags:      updatedPost.Tags,
		CreatedAt: updatedPost.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: updatedPost.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	responses.JSON(c, http.StatusOK, gin.H{
		"success": true,
		"message": "Post updated successfully",
		"data":    response,
	})
}

// GET /posts/search-by-tag?tag=<tag_name> - Search posts by tag
func (h *PostHandler) SearchPostsByTag(c *gin.Context) {
	tag := c.Query("tag")
	if tag == "" {
		responses.Error(c, http.StatusBadRequest, nil, "Tag parameter is required")
		return
	}

	posts, err := h.service.SearchPostsByTag(c.Request.Context(), tag)
	if err != nil {
		responses.Error(c, http.StatusInternalServerError, err, "Failed to search posts by tag")
		return
	}

	postResponses := make([]dto.PostResponse, len(posts))
	for i, post := range posts {
		postResponses[i] = dto.PostResponse{
			ID:        post.ID,
			Title:     post.Title,
			Content:   post.Content,
			Tags:      post.Tags,
			CreatedAt: post.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: post.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	responses.JSON(c, http.StatusOK, gin.H{
		"success": true,
		"message": "Posts found successfully",
		"data":    postResponses,
	})
}

// GET /posts/search?q=<query_string> - Search posts using Elasticsearch
func (h *PostHandler) SearchPosts(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		responses.Error(c, http.StatusBadRequest, nil, "Query parameter is required")
		return
	}

	posts, err := h.service.SearchPosts(c.Request.Context(), query)
	if err != nil {
		responses.Error(c, http.StatusInternalServerError, err, "Failed to search posts")
		return
	}

	postResponses := make([]dto.PostResponse, len(posts))
	for i, post := range posts {
		postResponses[i] = dto.PostResponse{
			ID:        post.ID,
			Title:     post.Title,
			Content:   post.Content,
			Tags:      post.Tags,
			CreatedAt: post.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt: post.UpdatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	responses.JSON(c, http.StatusOK, gin.H{
		"success": true,
		"message": "Posts found successfully",
		"data":    postResponses,
	})
}
