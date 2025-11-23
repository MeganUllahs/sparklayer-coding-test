package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

// Todo represents a todo item as defined in the OpenAPI spec
type Todo struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// In-memory storage for todos with mutex for thread safety
var (
	todos []Todo
	mutex sync.RWMutex
)

func main() {
	// Initialize with some sample todos for testing
	todos = []Todo{
		{Title: "Sample Todo", Description: "This is a sample todo item"},
	}

	// Set up routes
	http.HandleFunc("/", ToDoListHandler)
	
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

func ToDoListHandler(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	switch r.Method {
	case "GET":
		handleGetTodos(w, r)
	case "POST":
		handleCreateTodo(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
	}
}

// handleGetTodos handles GET / - returns all todos
func handleGetTodos(w http.ResponseWriter, r *http.Request) {
	mutex.RLock()
	defer mutex.RUnlock()

	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(todos); err != nil {
		log.Printf("Error encoding todos: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
	}
}

// handleCreateTodo handles POST / - adds a new todo
func handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	var newTodo Todo
	
	// Decode the request body
	if err := json.NewDecoder(r.Body).Decode(&newTodo); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON format"})
		return
	}

	// Validate required fields as per OpenAPI spec
	if newTodo.Title == "" || newTodo.Description == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Title and description are required"})
		return
	}

	// Add the todo to in-memory storage
	mutex.Lock()
	todos = append(todos, newTodo)
	mutex.Unlock()

	// Return the created todo
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(newTodo)
}
