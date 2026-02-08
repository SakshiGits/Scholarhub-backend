package main

import (
	"log"
	"scholarship/internal/config"
	"scholarship/internal/database"
	"scholarship/internal/handlers"
	middleware "scholarship/internal/middlerware"

	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	var cfg *config.Config
	var err error
	cfg, err = config.Load() //loading configuration - important

	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	var pool *pgxpool.Pool
	pool, err = database.Connect(cfg.DatabaseURL) //using configuration - to pool
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	defer pool.Close()

	//creating a router
	var router *gin.Engine = gin.Default()
	router.SetTrustedProxies(nil)

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message":  "Hello, World!",
			"status":   "success",
			"database": "connected",
		})
	})

	router.POST("/scholarship", handlers.CreateScholarshipHandler(pool))
	router.GET("/scholarships", handlers.GetAllScholarshipsHandler(pool))
	router.GET("/scholarships/:id", handlers.GetScholarshipByIDHandler(pool))

	auth := router.Group("/auth")
	{
		auth.POST("/register", handlers.CreateUserHandler(pool))
		auth.POST("/login", handlers.LoginUserHandler(pool, cfg))
		auth.GET("/me", middleware.AuthMiddleware(cfg), handlers.MeHandler(pool))
	}

	router.Run(":" + cfg.Port)
}
