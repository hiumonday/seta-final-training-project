package router

import (
	"go_service/internal/handlers"

	"github.com/gin-gonic/gin"
)

// PostRoutes sets up routes for post-related operations
func PostRoutes(rg *gin.RouterGroup, h *handlers.PostHandler) {
	posts := rg.Group("/posts")
	{
		posts.POST("", h.CreatePost)
		posts.GET("/:id", h.GetPostByID)
		posts.PUT("/:id", h.UpdatePost)
		posts.GET("/search-by-tag", h.SearchPostsByTag)
		posts.GET("/search", h.SearchPosts)
	}
}
