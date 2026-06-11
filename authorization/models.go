package main

// The Item (Clothing)
type Item struct {
    ID       int    `json:"id"`
    Name     string `json:"name"`
    Category string `json:"category"`
}

// The User
type User struct {
    ID           int    `json:"id"`
    Email        string `json:"email"`
    PasswordHash string `json:"-"` // The "-" means: never send this in JSON!
}

// For receiving login data
type Credentials struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}