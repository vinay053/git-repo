package handlers

import (
	"activity-tracker/database"
	"encoding/csv"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// ImportStudentsCSV parses an uploaded file and streams data straight into the database
func ImportStudentsCSV(c *gin.Context) {
	classIDStr := c.Param("class_id")
	classID, _ := strconv.Atoi(classIDStr)

	// 1. Retrieve the file from the multipart form request
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file found in request"})
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed opening file"})
		return
	}
	defer file.Close()

	// 2. Read lines using Go's native CSV reader
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid CSV structure format"})
		return
	}

	// 3. Open a high-speed SQL batch transaction
	tx, err := database.DB.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction configuration error"})
		return
	}

	stmt, _ := tx.Prepare(`INSERT OR IGNORE INTO students (class_id, roll_number, name, details) VALUES (?, ?, ?, ?)`)
	defer stmt.Close()

	// Skip header line (e.g. roll_number, name, details) if present
	for i, row := range records {
		if i == 0 && (row[0] == "roll_number" || row[0] == "Roll") {
			continue 
		}
		if len(row) >= 2 {
			details := ""
			if len(row) > 2 {
				details = row[2]
			}
			_, _ = stmt.Exec(classID, row[0], row[1], details)
		}
	}

	// Commit batch records instantly
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed committing roster data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Roster file parsed and imported successfully"})
}