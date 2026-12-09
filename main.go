package main

import (
	"log"
	"net/http"

	"ian.dev/todos/handlers"
)

func main() {
	router := http.NewServeMux()

	router.HandleFunc("GET /{$}", handlers.TodoHandler)
	router.HandleFunc("GET /todos", handlers.GetTodos)
	router.HandleFunc("POST /todos", handlers.AddTodo)
	router.HandleFunc("DELETE /todos/{id}", handlers.DeleteTodo)
	router.HandleFunc("GET /users", handlers.GetUsers)
	router.HandleFunc("GET /users/{id}", handlers.GetUser)
	router.HandleFunc("POST /users", handlers.AddUser)
	router.HandleFunc("GET /posts", handlers.GetPosts)
	router.Handle("/static/", http.HandlerFunc(handlers.GetImages))

	log.Print("Server started on port 8080")
	err := http.ListenAndServe(":8080", router)
	if err != nil {
		log.Fatal(err)
	}
}
