package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)
func GetUserHandler(w http.ResponseWriter,r *http.Request){
    vars:=mux.Vars(r)
    userID:=vars["id"]
    fmt.Fprintf(w,"Fetching data for User ID: %s",userID)
}

func main() {
    r := mux.NewRouter()

    // Route with a path parameter
    r.HandleFunc("/user/{id}", GetUserHandler)

    fmt.Println("🚀 Server running on :8000")
    http.ListenAndServe(":8000", r) // Pass 'r' instead of nil
}