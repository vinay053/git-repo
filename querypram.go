package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func greethandler(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    age := r.URL.Query().Get("age")
    fmt.Printf("%s of age %s\n", name, age)
    fmt.Fprintf(w, "Hello %s, you are %s years old!", name, age)
}

func multiply(w http.ResponseWriter, r *http.Request) {
    x := r.URL.Query().Get("x")
    y := r.URL.Query().Get("y")
    
    x1, err := strconv.Atoi(x)
    if err != nil {
        fmt.Fprintf(w, "Error: x must be a number!")
        return
    }
    
    y1, err := strconv.Atoi(y)
    if err != nil {
        fmt.Fprintf(w, "Error: y must be a number!")
        return
    }
    
    fmt.Fprintf(w, "%d × %d = %d", x1, y1, x1*y1)
}

func main() {
    http.HandleFunc("/greet", greethandler)
    http.HandleFunc("/multiply", multiply)
    
    fmt.Println("🚀 Server started on http://localhost:8000")
    fmt.Println("Try: http://localhost:8000/greet?name=John&age=25")
    
    http.ListenAndServe(":8000", nil)
}