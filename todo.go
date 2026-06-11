package main

import "fmt"

type Todo struct {
    ID    int    `json:"id"`
    Task  string `json:"task"`
    Done  bool   `json:"done"`
}

type TodoRepository interface {
    Save(t Todo)          // Must be able to save a todo
    GetAll() []Todo       // Must be able to give us the whole list
}

type MemoryRepo struct {
    list []Todo // Our "fake" database
}

// Following the "Save" rule
func (r *MemoryRepo) Save(t Todo) {
    r.list = append(r.list, t)
}

// Following the "GetAll" rule
func (r *MemoryRepo) GetAll() []Todo {
    return r.list
}

type TodoHandler struct {
    Repo TodoRepository // He just needs someone who follows the rules
}

func (h *TodoHandler) AddTodo(taskName string) {
    newTodo := Todo{ID: 1, Task: taskName, Done: false}
    
    // He uses the "Remote Control" (Interface) to save
    h.Repo.Save(newTodo) 
    fmt.Println("Waiter: I've asked the storage guy to save your task!")
}

func main() {
    // 1. Create the storage (The Warehouse Manager)
    myStorage := &MemoryRepo{}

    // 2. Create the waiter and GIVE him the storage
    myWaiter := &TodoHandler{Repo: myStorage}

    // 3. Use the waiter
    myWaiter.AddTodo("Learn Go Interfaces")
    
    // Let's see if it's there
    fmt.Println("Current List:", myStorage.GetAll())
}