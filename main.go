package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
)

type Post struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Author  string `json:"author"`
}

var (
	posts  = make(map[int]Post)
	nextID = 1
	mu     sync.RWMutex
)

func showAllPosts(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	slice := make([]Post, 0, len(posts))
	for _, post := range posts {
		slice = append(slice, post)
	}
	json.NewEncoder(w).Encode(slice)
}

func showPostByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	idString := vars["id"]

	id, err := strconv.Atoi(idString)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "id должно являться целым числом!")
		return
	}

	mu.RLock()
	defer mu.RUnlock()
	post, exists := posts[id]
	if !exists {
		writeJSONError(w, http.StatusNotFound, "Поста с таким ID не существует!")
		return
	}

	json.NewEncoder(w).Encode(post)
}

func writeJSONError(w http.ResponseWriter, status int, text string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": text})
}

func createPostHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var post Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		writeJSONError(w, http.StatusBadRequest, "неверные данные JSON")
		return
	}

	if post.Author == "" || post.Title == "" {
		writeJSONError(w, http.StatusBadRequest, "Автор и название поста строго должны быть указаны!")
		return
	}
	mu.Lock()
	defer mu.Unlock()

	post.ID = nextID
	posts[nextID] = post
	nextID++

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"good": "Пост успешно создан"})
}

func deletePostByIDHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	idString := vars["id"]

	id, err := strconv.Atoi(idString)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "id должно быть целым числом!")
		return
	}

	mu.Lock()
	defer mu.Unlock()
	_, exists := posts[id]
	if !exists {
		writeJSONError(w, http.StatusNotFound, "Поста с таким id не существует!")
		return
	}

	delete(posts, id)
	json.NewEncoder(w).Encode(map[string]string{"message": "пост успешно удален"})
}

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/posts", showAllPosts).Methods(http.MethodGet)
	r.HandleFunc("/posts/{id}", showPostByIDHandler).Methods(http.MethodGet)
	r.HandleFunc("/posts", createPostHandler).Methods(http.MethodPost)
	r.HandleFunc("/posts/{id}", deletePostByIDHandler).Methods(http.MethodDelete)

	fmt.Println("Запускаем сервер: 8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
	fmt.Println("Конец программы")
}
