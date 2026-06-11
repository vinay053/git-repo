package main

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
    // 1. Connect to DB
    godotenv.Load()
    //port:=os.Getenv("PORT")
    connStr := "host=localhost port=5432 user=postgres password=1234 dbname=inventorydb sslmode=disable"
    db, err := sql.Open("postgres", connStr)
    if err != nil { panic(err) }

    // 2. Initialize Worker (Repo) and Manager (Handler)
    repo := &PostgresRepo{DB: db}
    h := &BaseHandler{UserRepo: repo, ItemRepo: repo}

    // 3. Router
    r := mux.NewRouter()

    // Public Routes
    r.HandleFunc("/register", h.Register).Methods("POST")
    r.HandleFunc("/login", h.Login).Methods("POST")

    // Protected Routes (Uses the Middleware)
    api := r.PathPrefix("/api").Subrouter()
    api.Use(AuthMiddleware)
    api.HandleFunc("/items", h.ViewItems).Methods("GET")

    fmt.Println("Server running on :8000 🚀")
    http.ListenAndServe(":8000", r)
}