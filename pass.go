package main

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

type LoginResponse struct{
    Success bool `json:"success"`
    Message string `json:message"`
}

func loginHandler(w http.ResponseWriter, r *http.Request){
    w.Header().Set("Content-Type","application/json")
    password:=r.URL.Query().Get("pass")
    if password=="go123" {
        resp := LoginResponse{Success: true, Message: "Welcome!"}
        w.WriteHeader(http.StatusOK) 
        json.NewEncoder(w).Encode(resp)
    } else { 
        resp := LoginResponse{Success: false, Message: "Wrong password!"}
        w.WriteHeader(http.StatusUnauthorized) 
        json.NewEncoder(w).Encode(resp)
    }
}
func main() {
    r := mux.NewRouter()
    r.HandleFunc("/login", loginHandler).Methods("GET")
    http.ListenAndServe(":8000", r)
}