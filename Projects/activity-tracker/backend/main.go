package main

import (
	"activity-tracker/database"
	"activity-tracker/handlers"
	"log"

	"github.com/gin-gonic/gin"
)

// CORSMiddleware intercepts pre-flight requests and gives instant clearances
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		// CRITICAL FIX: Handle the OPTIONS method globally before anything else runs
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204) // Retuns 204 No Content instantly
			return
		}

		c.Next()
	}
}

func main() {
	err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	log.Println("Database initialized successfully.")

	// Set Gin to Release Mode or Keep default for logs
	r := gin.Default()

	// 1. MUST apply the CORS middleware FIRST before setting up routes
	r.Use(CORSMiddleware())

	r.StaticFile("/", "./index.html")
	
	// Simple health check endpoint
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// Student Routes
	r.POST("/students", handlers.CreateStudent)
	r.GET("/students", handlers.GetStudents)
	r.PUT("/students/:id", handlers.UpdateStudent)
	r.DELETE("/students/:id", handlers.DeleteStudent)

	// Activity Routes
	r.POST("/activities", handlers.CreateActivity)
	r.GET("/activities", handlers.GetActivities)
	r.PUT("/activities/:id", handlers.UpdateActivity)
	r.DELETE("/activities/:id", handlers.DeleteActivity)

	// Completion Routes
	r.POST("/completions", handlers.MarkCompletion)
	r.DELETE("/completions", handlers.UnmarkCompletion)
	r.GET("/activities/:id/report", handlers.GetActivityReport)

	// Auth & Class Bubble Routes
	r.POST("/login", handlers.Login) //  Add "(db)" right here!
    r.GET("/classes", handlers.GetClasses)
    r.POST("/classes", handlers.CreateClass)

	// Add this line inside your main() route mappings:
	r.POST("/classes/:class_id/import", handlers.ImportStudentsCSV)

	log.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}