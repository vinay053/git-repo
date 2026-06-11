package main

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"

    "github.com/gorilla/mux"
    _ "github.com/lib/pq"
)

type Item struct{
    ID int `json:"id"`
    Name string `json:"name"`
    Category string `json:"category"`
    Price int `json:"price"`
}
type Response struct{
    Success bool `json:"success"`
    Message string `json:"Message"`
}

type ItemRepository interface{
    GetAll() ([]Item, error)        // Returns a list of items and an error
    GetByID(id int) (Item, error)   // Returns one item and an error
    Delete(id int) error
}

type SQLRepository struct {
    DB *sql.DB // The worker needs the database connection to do his job
}

type ItemHandler struct {
    Repo ItemRepository // He doesn't care if it's SQL or a text file, as long as it follows the rules
}
func (r *SQLRepository) GetByID(id int) (Item, error) {
    var item Item
    query := "SELECT id, name, category, price FROM items WHERE id=$1"
    err := r.DB.QueryRow(query, id).Scan(&item.ID, &item.Name, &item.Category, &item.Price)
    return item, err
}

func (r *SQLRepository) GetAll()([]Item,error){
    rows, err := r.db.Query("SELECT id, name, category, price FROM items")
    if err != nil {
        return nil,err
    }
    defer rows.Close()
    var items []Item
    for rows.Next() {
        var item Item
        err := rows.Scan(&item.ID, &item.Name, &item.Category, &item.Price)
        if err != nil {
            http.Error(w, "Scan error", http.StatusInternalServerError)
            return
        }
        items = append(items, item)
    }
    return items,nil
}
func (r *SQLRepository) Delete(id int) (error){
    result, err := db.Exec("DELETE FROM items WHERE id=$1", id)
    if err != nil {
        http.Error(w, "DB error", http.StatusInternalServerError)
        return
    }
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        http.Error(w, "Error checking delete", http.StatusInternalServerError)
        return
    }
    if rowsAffected == 0 {
        http.Error(w, "Item not found", http.StatusNotFound)
        return
    }
    json.NewEncoder(w).Encode(Response{
        Success: true,
        Message: "Item deleted",
    })
}

func insertItem(w http.ResponseWriter, r *http.Request){
    var newItem Item
    decoder:=json.NewDecoder(r.Body)
    err:=decoder.Decode(&newItem)
    if err!=nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }
    query := `
        INSERT INTO items (name, category, price)
        VALUES ($1, $2, $3)
        RETURNING id
    `
    err = db.QueryRow(query, newItem.Name, newItem.Category, newItem.Price).Scan(&newItem.ID)
    w.Header().Set("Content-Type","application/json")
    res:=Response{Success: true,Message:"User has been added" }
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(res)
}
func enableCors(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

        if r.Method == "OPTIONS" {
            return
        }

        next.ServeHTTP(w, r)
    })
}
func (h *ItemHandler) viewItems(w http.ResponseWriter, r *http.Request){
    w.Header().Set("Content-Type","application/json")
    items, err := h.Repo.GetAll()
    if err != nil {
        http.Error(w, "DB error", http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(items)
}
func (h *ItemHandler) viewItem(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, _ := strconv.Atoi(vars["id"])

    // Call the worker instead of writing SQL!
    item, err := h.Repo.GetByID(id) 

    if err != nil {
        http.Error(w, "Not found", 404)
        return
    }
    json.NewEncoder(w).Encode(item)
}
func delItem(w http.ResponseWriter, r *http.Request){
    vars:=mux.Vars(r)
    idstr:=vars["id"]
    id,err:=strconv.Atoi(idstr)
    if err != nil {
        http.Error(w, "Invalid ID", http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type","application/json")
    result, err := db.Exec("DELETE FROM items WHERE id=$1", id)
    if err != nil {
        http.Error(w, "DB error", http.StatusInternalServerError)
        return
    }
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        http.Error(w, "Error checking delete", http.StatusInternalServerError)
        return
    }
    if rowsAffected == 0 {
        http.Error(w, "Item not found", http.StatusNotFound)
        return
    }
    json.NewEncoder(w).Encode(Response{
        Success: true,
        Message: "Item deleted",
    })

}

var db *sql.DB

func initDB() {
    var err error

    connStr := "host=localhost port=5432 user=postgres password=1234 dbname=inventorydb sslmode=disable"

    db, err = sql.Open("postgres", connStr)
    if err != nil {
        panic(err)
    }

    err = db.Ping()
    if err != nil {
        panic(err)
    }

    fmt.Println("Connected to PostgreSQL 🚀")
}

func main() {
    initDB()
    r := mux.NewRouter()
    r.HandleFunc("/item", insertItem).Methods("POST")
    r.HandleFunc("/item", viewItems).Methods("GET")
    r.HandleFunc("/item/{id}", viewItem).Methods("GET")
    r.HandleFunc("/item/{id}", delItem).Methods("DELETE")
    http.ListenAndServe(":8000", enableCors(r))
}
func idGenerator() func() int {
    id := 0

    return func() int {
        id++
        return id
    }
}
var nextID = idGenerator()
this is a code I built can you explain here?