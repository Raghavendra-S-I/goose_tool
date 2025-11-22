package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

type API struct {
	DB *sql.DB
}

func New(db *sql.DB) *API {
	return &API{DB: db}
}

func (a *API) Routes() {
	http.HandleFunc("/users", a.getUsers)
}

func (a *API) getUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query("SELECT id, name, email, created_at FROM users ORDER BY id")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	type User struct {
		ID        int    `json:"id"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		CreatedAt string `json:"created_at"`
	}

	users := []User{}
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt)
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
