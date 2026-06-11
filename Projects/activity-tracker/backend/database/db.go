package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() error {
	var err error
	// Opens or creates the tracker.db file locally
	DB, err = sql.Open("sqlite3", "./tracker.db")
	if err != nil {
		return err
	}

	// SQL schema setup string
	schema := `
	CREATE TABLE IF NOT EXISTS classes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE
	);

	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		roll_number TEXT NOT NULL UNIQUE,
		class_id INTEGER,
		FOREIGN KEY(class_id) REFERENCES classes(id)
	);

	CREATE TABLE IF NOT EXISTS activities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS completions (
		student_id INTEGER,
		activity_id INTEGER,
		status TEXT DEFAULT 'pending',
		PRIMARY KEY (student_id, activity_id),
		FOREIGN KEY(student_id) REFERENCES students(id) ON DELETE CASCADE,
		FOREIGN KEY(activity_id) REFERENCES activities(id) ON DELETE CASCADE
	);`

	_, err = DB.Exec(schema)
	if err != nil {
		log.Printf("Schema execution failed: %v", err)
		return err
	}

	return nil
}

func createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS teachers (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS classes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		teacher_id INTEGER NOT NULL,
		FOREIGN KEY (teacher_id) REFERENCES teachers(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		class_id INTEGER NOT NULL,
		roll_number TEXT NOT NULL,
		name TEXT NOT NULL,
		details TEXT,
		FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE CASCADE,
		UNIQUE(class_id, roll_number)
	);

	CREATE TABLE IF NOT EXISTS activities (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		class_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		description TEXT,
		deadline TEXT,
		category TEXT NOT NULL,
		FOREIGN KEY (class_id) REFERENCES classes(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS completions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		student_id INTEGER NOT NULL,
		activity_id INTEGER NOT NULL,
		completed_at TEXT DEFAULT CURRENT_TIMESTAMP,
		notes TEXT,
		FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
		FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE CASCADE,
		UNIQUE(student_id, activity_id)
	);`

	// FIXED: Changed database.DB.Exec to just DB.Exec
	_, err := DB.Exec(schema)
	return err
}