package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type BaseHandler struct {
    UserRepo UserRepository
    ItemRepo ItemRepository
}

// 1. REGISTER
func (h *BaseHandler) Register(w http.ResponseWriter, r *http.Request) {
    var creds Credentials
    json.NewDecoder(r.Body).Decode(&creds)

    // Hash the password
    hash, _ := bcrypt.GenerateFromPassword([]byte(creds.Password), 10)

    // Save user
    err := h.UserRepo.CreateUser(creds.Email, string(hash))
    if err != nil {
        http.Error(w, "User already exists", http.StatusBadRequest)
        fmt.Println("DB Error:", err) 
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]string{"message": "User created"})
}

// 2. LOGIN (This generates the JWT)
func (h *BaseHandler) Login(w http.ResponseWriter, r *http.Request) {
    var creds Credentials
    json.NewDecoder(r.Body).Decode(&creds)

    // Get user from DB
    user, err := h.UserRepo.GetByEmail(creds.Email)
    if err != nil {
        http.Error(w, "User not found", http.StatusUnauthorized)
        return
    }

    // Compare passwords
    err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(creds.Password))
    if err != nil {
        http.Error(w, "Invalid password", http.StatusUnauthorized)
        return
    }

    // Create JWT
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "user_id": user.ID,
        "exp":     time.Now().Add(time.Hour * 24).Unix(),
    })

    tokenString, _ := token.SignedString(jwtSecret)
    json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}

// 3. PROTECTED: VIEW ITEMS
func (h *BaseHandler) ViewItems(w http.ResponseWriter, r *http.Request) {
    items, err := h.ItemRepo.GetAll()
    if err != nil {
        http.Error(w, "DB error", 500)
        return
    }
    json.NewEncoder(w).Encode(items)
}