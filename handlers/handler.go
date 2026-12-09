package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"

	"ian.dev/todos/posts"
	"ian.dev/todos/todo"
	"ian.dev/todos/users"
)

func TodoHandler(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, "Welcome to todos backend")
	log.Print("GET /")
}

func GetTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo.Todos)
	log.Print("GET /todos")
}

func AddTodo(w http.ResponseWriter, r *http.Request) {
	var newTodo todo.Todo

	err := json.NewDecoder(r.Body).Decode(&newTodo)

	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		log.Printf("Error decoding request body: %v", err)
		return
	}

	if newTodo.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		log.Printf("Error: missing title")
		return
	}

	newTodo.Id = todo.NextId
	todo.Todos = append(todo.Todos, newTodo)
	todo.NextId++

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) //--> 201 Created
	json.NewEncoder(w).Encode(newTodo)
	log.Printf("POST /todos - created todo: %d", newTodo.Id)
}

func DeleteTodo(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		log.Printf("Error: invalid id: %s", idStr)
		return
	}

	//find and delete
	for i, t := range todo.Todos {
		if t.Id == id {
			todo.Todos = append(todo.Todos[:i], todo.Todos[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			log.Printf("DELETE /todos/%d", id)
			return
		}
	}

	//todo not found
	http.Error(w, "Todo not found", http.StatusNotFound)
	log.Printf("Error: todo not found: %d", id)
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users.Users)
	log.Print("GET /users")
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		log.Printf("Error: invalid id: %s", idStr)
		return
	}

	for _, user := range users.Users {
		if user.Id == id {
			json.NewEncoder(w).Encode(user)
			log.Printf("GET /users/%d", id)
			return
		}
	}

	http.Error(w, "User not found", http.StatusNotFound)
	log.Printf("Error: user not found: %d", id)
}

func AddUser(w http.ResponseWriter, r *http.Request) {
	var newUser users.User

	err := json.NewDecoder(r.Body).Decode(&newUser)

	if err != nil {
		http.Error(w, "Invalid request body ", http.StatusBadRequest)
		log.Printf("Error decoding request body %v", err)
		return
	}

	if newUser.Name == "" || newUser.Email == "" {
		http.Error(w, "Name and Email is required", http.StatusBadRequest)
		log.Print("Name or email missing")
		return
	}

	user := users.Append(newUser)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
	log.Printf("POST /users Created new user id: %d", user.Id)
}

func GetPosts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts.Posts)
	log.Print("GET /posts")
}

func GetImages(w http.ResponseWriter, r *http.Request) {
	log.Println("Fileserver hit: ", r.URL.Path)
	http.StripPrefix("/static/", http.FileServer(http.Dir("static"))).ServeHTTP(w, r)
}
