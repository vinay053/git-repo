package handlers

import (
	"activity-tracker/database"
	"activity-tracker/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateStudent adds a new student scoped to a class
func CreateStudent(c *gin.Context) {
	var student models.Student
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid format"})
		return
	}

	// CHANGED: Includes class_id now
	query := `INSERT INTO students (class_id, roll_number, name, details) VALUES (?, ?, ?, ?)`
	result, err := database.DB.Exec(query, student.ClassID, student.RollNumber, student.Name, student.Details)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	student.ID = int(id)
	c.JSON(http.StatusCreated, student)
}

// GetStudents fetches all students belonging to the chosen class
func GetStudents(c *gin.Context) {
	classID := c.Query("class_id") // Read filter parameter

	query := `SELECT id, class_id, roll_number, name, COALESCE(details, '') FROM students WHERE class_id = ?`
	rows, err := database.DB.Query(query, classID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	students := []models.Student{}
	for rows.Next() {
		var s models.Student
		if err := rows.Scan(&s.ID, &s.ClassID, &s.RollNumber, &s.Name, &s.Details); err != nil {
			continue
		}
		students = append(students, s)
	}
	c.JSON(http.StatusOK, students)
}

// UpdateStudent modifies an existing student's data
func UpdateStudent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	var student models.Student
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data format"})
		return
	}

	query := `UPDATE students SET roll_number = ?, name = ?, details = ? WHERE id = ?`
	_, err = database.DB.Exec(query, student.RollNumber, student.Name, student.Details, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update student"})
		return
	}

	student.ID = id
	c.JSON(http.StatusOK, student)
}

// DeleteStudent removes a student from the database
func DeleteStudent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	query := `DELETE FROM students WHERE id = ?`
	result, err := database.DB.Exec(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete student"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Student deleted successfully"})
}