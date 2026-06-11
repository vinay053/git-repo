package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type emp struct{
    Username string `json:"username"`
    Age int `json:"age"`
    Status bool `json:"is_active"`
}

type EmpResponse struct{
    Success bool `json:"success"`
    Message string `json:"message"`
}


func CreateEmp(w http.ResponseWriter, r *http.Request){
    var newEmp emp
    decoder:=json.NewDecoder(r.Body)
    err:=decoder.Decode(&newEmp)

    if err!=nil{
        http.Error(w,"Invalid", http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type","application/json")
    res:=EmpResponse{Success: true,
        Message: fmt.Sprintf("Employee %s has been added", newEmp.Username)}
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(res)
}
func main() {
    r := mux.NewRouter()
    r.HandleFunc("/employee", CreateEmp).Methods("POST")

    fmt.Println("🚀 Server listening on http://localhost:8000")
    http.ListenAndServe(":8000", r)
}