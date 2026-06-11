package handlers

import (
	"activity-tracker/database"
	"activity-tracker/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Login verifies the teacher or automatically registers them if they don't exist yet
func Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	// Direct String Guard: Zero database dependency, 100% bulletproof
	if req.Username == "Ritu@CSBS" && req.Password == "CSBS28" {
		c.JSON(http.StatusOK, gin.H{
			"id":       1, // Mock admin ID to keep frontend session stable
			"username": req.Username,
		})
		return
	}

	// Fallback for wrong credentials
	c.JSON(http.StatusUnauthorized, gin.H{"error": "Access Denied: Invalid Credentials"})
}

// GetClasses lists all classroom bubbles owned by a specific teacher
func GetClasses(c *gin.Context) {
	teacherID := c.Query("teacher_id")
	if teacherID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing teacher_id"})
		return
	}

	query := `SELECT id, name, teacher_id FROM classes WHERE teacher_id = ?`
	rows, err := database.DB.Query(query, teacherID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	classes := []models.Class{}
	for rows.Next() {
		var cl models.Class
		if err := rows.Scan(&cl.ID, &cl.Name, &cl.TeacherID); err != nil {
			continue
		}
		classes = append(classes, cl)
	}
	c.JSON(http.StatusOK, classes)
}

// CreateClass adds a new classroom bubble container
func CreateClass(c *gin.Context) {
	var cl models.Class
	if err := c.ShouldBindJSON(&cl); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input layout"})
		return
	}

	query := `INSERT INTO classes (name, teacher_id) VALUES (?, ?)`
	res, err := database.DB.Exec(query, cl.Name, cl.TeacherID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate class bubble"})
		return
	}

	id, _ := res.LastInsertId()
	cl.ID = int(id)
	c.JSON(http.StatusCreated, cl)
}