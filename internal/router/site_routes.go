package router

import (
	"go_service/internal/handlers"
	"go_service/internal/repositories"
	"go_service/internal/services"

	"go_service/pkg/elasticsearch"
	"go_service/pkg/redisclient"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"gorm.io/gorm"
)

func SetupRouter(router *gin.Engine, db *gorm.DB) {
	//Repositories

	postRepo := repositories.NewPostRepository(db)

	// Cache clients
	redis_client := redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_ADDRESS"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0, // Use default DB
		Protocol: 2, // Connection protocol
	})
	postCache := redisclient.NewPostCache(redis_client)

	// Elasticsearch client
	esClient := elasticsearch.NewClient()
	esClient.CreateIndex()

	//Services
	postService := services.NewPostService(postRepo, postCache, esClient)

	// Handlers
	postHandler := handlers.NewPostHandler(postService)

	//health check
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "pong"})
	})

	//v1 api
	v1 := router.Group("/api/v1")

	protectedRoutes := v1.Group("/")

	// Set up routes

	PostRoutes(protectedRoutes, postHandler)

}
