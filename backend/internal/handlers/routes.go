package handlers

import (
	"encoding/json"
	"net/http"
	"fmt"
	"time"

	"github.com/go-chi/chi/v5"
)

type AppInfo struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Desc     string `json:"description"`
	Category string `json:"category"`
	Version  string `json:"version"`
}

type DataItem struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func RegisterRoutes(r chi.Router) {
	r.Get("/info", getInfo)
	r.Get("/items", getItems)
	r.Post("/items", createItem)
	r.Get("/items/{id}", getItem)
	r.Put("/items/{id}", updateItem)
	r.Delete("/items/{id}", deleteItem)
}

func getInfo(w http.ResponseWriter, r *http.Request) {
	info := AppInfo{
		ID:       67,
		Name:     "Webhook Tester",
		Desc:     "Test and debug webhooks with request inspection",
		Category: "Dev Tools",
		Version:  "1.0.0",
	}
	json.NewEncoder(w).Encode(info)
}

func getItems(w http.ResponseWriter, r *http.Request) {
	items := []DataItem{}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func createItem(w http.ResponseWriter, r *http.Request) {
	var item DataItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	item.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)
}

func getItem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	item := DataItem{ID: id, Title: "Sample", Content: "Sample item", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	json.NewEncoder(w).Encode(item)
}

func updateItem(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var item DataItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	item.ID = id
	item.UpdatedAt = time.Now()
	json.NewEncoder(w).Encode(item)
}

func deleteItem(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
