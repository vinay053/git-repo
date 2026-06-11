package main

import "database/sql"

// The Rulebook for Clothing Items
type ItemRepository interface {
    GetAll() ([]Item, error)
    Create(item Item) error
}

// The Rulebook for Users
type UserRepository interface {
    CreateUser(email string, hash string) error
    GetByEmail(email string) (User, error)
}

// This is our actual "Worker" struct that will hold the DB connection
type PostgresRepo struct {
    DB *sql.DB
}
func (r *PostgresRepo) GetAll() ([]Item, error) {
    rows, err := r.DB.Query("SELECT id, name, category FROM items")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var items []Item
    for rows.Next() {
        var i Item
        rows.Scan(&i.ID, &i.Name, &i.Category)
        items = append(items, i)
    }
    return items, nil
}
func (r *PostgresRepo) CreateUser(email string, hash string) error {
    _, err := r.DB.Exec("INSERT INTO users (email, password_hash) VALUES ($1, $2)", email, hash)
    return err
}
func (r *PostgresRepo) GetByEmail(email string) (User, error) {
    var u User
    err := r.DB.QueryRow("SELECT id, email, password_hash FROM users WHERE email=$1", email).Scan(&u.ID, &u.Email, &u.PasswordHash)
    return u, err
}
// 4. Create a new clothing item
func (r *PostgresRepo) Create(item Item) error {
    query := "INSERT INTO items (name, category) VALUES ($1, $2)"
    _, err := r.DB.Exec(query, item.Name, item.Category)
    return err
}