package handlers

import (
	"activity-tracker/database"
	"activity-tracker/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateActivity adds a new activity
func CreateActivity(c *gin.Context) {
	var activity models.Activity

	if err := c.ShouldBindJSON(&activity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload format: " + err.Error()})
		return
	}

	if activity.Title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Activity Title cannot be empty"})
		return
	}
	if activity.ClassID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ClassID is required to scope this activity"})
		return
	}

	query := `INSERT INTO activities (class_id, title, description, deadline, category) 
              VALUES (?, ?, ?, ?, ?)`
	
	result, err := database.DB.Exec(query, 
		activity.ClassID, 
		activity.Title, 
		activity.Description, 
		activity.Deadline, 
		activity.Category,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database rejection: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	activity.ID = int(id)

	c.JSON(http.StatusCreated, activity)
}

// GetActivities retrieves all activities scoped to a classroom bubble sorted by deadline chronologically
func GetActivities(c *gin.Context) {
	// 1. Grab the class_id from the URL query params (e.g., /activities?class_id=3)
	classIDStr := c.Query("class_id")
	if classIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing class_id parameter"})
		return
	}

	classID, err := strconv.Atoi(classIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid class_id format"})
		return
	}

	// 2. Query using your global database context (database.DB) and COALESCE nulls safely
	query := `SELECT id, class_id, title, COALESCE(description, ''), COALESCE(deadline, ''), category 
	          FROM activities 
	          WHERE class_id = ? 
	          ORDER BY deadline ASC`

	rows, err := database.DB.Query(query, classID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	activities := []models.Activity{}
	for rows.Next() {
		var a models.Activity
		// 3. Make sure scan arguments exactly match the selected columns above
		err := rows.Scan(&a.ID, &a.ClassID, &a.Title, &a.Description, &a.Deadline, &a.Category)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Scan failure: " + err.Error()})
			return
		}
		activities = append(activities, a)
	}

	c.JSON(http.StatusOK, activities)
}

// UpdateActivity modifies an activity
func UpdateActivity(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid activity ID"})
		return
	}

	var activity models.Activity
	if err := c.ShouldBindJSON(&activity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data format"})
		return
	}

	query := `UPDATE activities SET title = ?, description = ?, deadline = ?, category = ? WHERE id = ?`
	_, err = database.DB.Exec(query, activity.Title, activity.Description, activity.Deadline, activity.Category, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update activity"})
		return
	}

	activity.ID = id
	c.JSON(http.StatusOK, activity)
}

// DeleteActivity removes an activity
func DeleteActivity(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid activity ID"})
		return
	}

	query := `DELETE FROM activities WHERE id = ?`
	result, err := database.DB.Exec(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete activity"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Activity not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Activity deleted successfully"})
}