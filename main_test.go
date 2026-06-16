package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func cleanPosts() {
	mu.Lock()
	defer mu.Unlock()
	nextID = 1
	posts = make(map[int]Post)
}

func TestCreatePost(t *testing.T) {
	cleanPosts()

	post := Post{
		Title:   "Название",
		Content: "Содержимое",
		Author:  "Автор",
	}

	body, err := json.Marshal(&post)
	if err != nil {
		t.Errorf("Ошибка закодировать данные для теста: %v", err)
	}

	r := httptest.NewRequest(http.MethodPost, "/posts", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	createPostHandler(w, r)

	mu.RLock()
	defer mu.RUnlock()
	if w.Code != http.StatusCreated {
		t.Errorf("Ожидался статус 201, получили %d", w.Code)
	}

	if len(posts) != 1 {
		t.Errorf("Ожидался один пост. Итого постов: %d", len(posts))
	}
	if nextID != 2 {
		t.Errorf("Следующий id должен быть равен 1, получился: %d", nextID)
	}
}

func TestShowAllPosts(t *testing.T) {
	cleanPosts()

	mu.Lock()
	posts[1] = Post{
		Title:   "Название",
		Content: "Содержимое",
		Author:  "Автор",
	}
	nextID = 2
	mu.Unlock()

	r := httptest.NewRequest(http.MethodGet, "/posts", nil)
	w := httptest.NewRecorder()

	showAllPosts(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("Ожидался статус 200, получили %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Ожидался Content-Type: application/json, получили %s",
			w.Header().Get("Content-Type"))
	}

	var response []Post
	err := json.NewDecoder(w.Body).Decode(&response)
	if err != nil {
		t.Errorf("Ошибка декодирования данных(постов): %v", err)
	}

	if len(response) != 1 {
		t.Errorf("Ожидалось постов 1, получили : %d", len(response))
	}
}

func TestShowPostByID(t *testing.T) {
	cleanPosts()

	mu.Lock()
	posts[1] = Post{
		Title:   "Название",
		Content: "Содержимое",
		Author:  "Автор",
	}
	nextID = 2
	mu.Unlock()

	router := mux.NewRouter()
	router.HandleFunc("/posts/{id}", showPostByIDHandler).Methods(http.MethodGet)

	r := httptest.NewRequest(http.MethodGet, "/posts/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("Ожидался статус код 200, получили: %d", http.StatusOK)
	}

	var post Post
	err := json.NewDecoder(w.Body).Decode(&post)
	if err != nil {
		t.Errorf("Ошибка декодирования данных: %v", err)
	}

	if post.Author != "Автор" || post.Content != "Содержимое" || post.Title != "Название" {
		t.Errorf("Данные поста по id не совпадают!")
	}
}

func TestShowPostNotFound(t *testing.T) {
	cleanPosts()

	router := mux.NewRouter()
	router.HandleFunc("/posts/{id}", showPostByIDHandler).Methods(http.MethodGet)

	r := httptest.NewRequest(http.MethodGet, "/posts/999", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("Ожидался статус код 404, получили %d", w.Code)
	}
}

func TestDeletePostByID(t *testing.T) {
	cleanPosts()

	mu.Lock()
	posts[3] = Post{
		ID:      3,
		Title:   "Пост для удаления",
		Content: "Содержимое",
		Author:  "Автор",
	}
	nextID = 4
	mu.Unlock()

	router := mux.NewRouter()
	router.HandleFunc("/posts/{id}", deletePostByIDHandler).Methods(http.MethodDelete)

	r := httptest.NewRequest(http.MethodDelete, "/posts/3", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("Ожидался код статуса 200, получили: %d", w.Code)
	}

	mu.RLock()
	defer mu.RUnlock()
	if _, exists := posts[3]; exists {
		t.Errorf("Пост должен был быть удален , но он существует")
	}
}

func TestDeletePostNotFound(t *testing.T) {
	cleanPosts()

	router := mux.NewRouter()
	router.HandleFunc("/posts/{id}", deletePostByIDHandler).Methods(http.MethodDelete)

	r := httptest.NewRequest(http.MethodDelete, "/posts/999", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, r)

	if w.Code != http.StatusNotFound {
		t.Errorf("Ожидался код статуса 404, получили %d", w.Code)
	}
}
