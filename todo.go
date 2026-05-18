package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Todo struct {
	// ID int 
	Text string 
	Done bool
}


// todos = []Todo{}

var nextID int = 1

var todos []Todo

func main() {
	http.HandleFunc("/todos", func (w http.ResponseWriter, r *http.Request) {
		if r.Method  == "GET" {
			fmt.Fprintln(w, json.NewEncoder(w).Encode(todos))
			return
		} else if r.Method == http.MethodPost {
			var newTodo Todo
			
			err := json.NewDecoder(r.Body).Decode(&newTodo)
			if err != nil {
				http.Error(w, "Bad request", http.StatusBadRequest)
				return
			}

			fmt.Fprintln(w, json.NewEncoder(w).Encode(newTodo))
			todos = append(todos, newTodo)
			return
		
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)

	})

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}