package models

type Teacher struct {
	ID           int    `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
}

type Class struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	TeacherID int    `json:"teacher_id"`
}

type Student struct {
	ID         int    `json:"id"`
	ClassID    int    `json:"class_id"` // Scoped to classroom bubble
	RollNumber string `json:"roll_number"`
	Name       string `json:"name"`
	Details    string `json:"details,omitempty"`
}

type Activity struct {
	ID          int    `json:"id"`
	ClassID     int    `json:"class_id"` // Scoped to classroom bubble
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Deadline    string `json:"deadline,omitempty"`
	Category    string `json:"category"`
}

type Completion struct {
	ID          int    `json:"id"`
	StudentID   int    `json:"student_id"`
	ActivityID  int    `json:"activity_id"`
	CompletedAt string `json:"completed_at"`
	Notes       string `json:"notes,omitempty"`
}

// LoginRequest handles the inbound payload from our authentication screen
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}