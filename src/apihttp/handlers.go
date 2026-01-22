package apihttp

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"

	"net/http"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func Health(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

func ListUsers(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode([]User{})
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	json.NewEncoder(w).Encode(User{ID: id, Name: "Joey"})
}
