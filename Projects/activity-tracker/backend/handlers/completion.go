package handlers

import (
	"activity-tracker/database"
	"activity-tracker/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// MarkCompletion logs that a student completed a specific activity
func MarkCompletion(c *gin.Context) {
	var comp models.Completion
	if err := c.ShouldBindJSON(&comp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data format"})
		return
	}

	// Insert or ignore if it already exists (thanks to the UNIQUE constraint)
	query := `INSERT INTO completions (student_id, activity_id, notes) 
			  VALUES (?, ?, ?) 
			  ON CONFLICT(student_id, activity_id) DO UPDATE SET notes = excluded.notes`
	
	result, err := database.DB.Exec(query, comp.StudentID, comp.ActivityID, comp.Notes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record completion: " + err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	comp.ID = int(id)
	
	c.JSON(http.StatusOK, gin.H{"message": "Completion recorded successfully", "data": comp})
}

// UnmarkCompletion removes a completion record (Undo action)
func UnmarkCompletion(c *gin.Context) {
	studentID := c.Query("student_id")
	activityID := c.Query("activity_id")

	if studentID == "" || activityID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing student_id or activity_id parameters"})
		return
	}

	query := `DELETE FROM completions WHERE student_id = ? AND activity_id = ?`
	_, err := database.DB.Exec(query, studentID, activityID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove completion"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Completion removed successfully"})
}

// GetActivityReport shows who completed a specific activity and who hasn't
func GetActivityReport(c *gin.Context) {
    activityID := c.Param("id")

    // FIX: Explicitly alias s.id AS student_id so it matches your frontend expectations
    query := `
        SELECT s.id AS student_id, s.roll_number, s.name, 
               CASE WHEN c.id IS NOT NULL THEN 1 ELSE 0 END as completed,
               COALESCE(c.completed_at, '') as completed_at,
               COALESCE(c.notes, '') as notes
        FROM students s
        LEFT JOIN completions c ON s.id = c.student_id AND c.activity_id = ?
    `
    rows, err := database.DB.Query(query, activityID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    defer rows.Close()

    type ReportRow struct {
        StudentID   int    `json:"student_id"`
        RollNumber  string `json:"roll_number"`
        Name        string `json:"name"`
        Completed   bool   `json:"completed"`
        CompletedAt string `json:"completed_at"`
        Notes       string `json:"notes"`
    }

    report := []ReportRow{}
    for rows.Next() {
        var r ReportRow
        var compInt int
        if err := rows.Scan(&r.StudentID, &r.RollNumber, &r.Name, &compInt, &r.CompletedAt, &r.Notes); err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
        r.Completed = compInt == 1
        report = append(report, r)
    }

    c.JSON(http.StatusOK, report)
}