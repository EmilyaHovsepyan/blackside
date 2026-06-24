package admin

import (
	"database/sql"
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type User struct {
	Username string `json:"username"`
	Balance  int    `json:"balance"`
}

func AdminPanel(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	tmp, err := template.ParseFiles("templates/admin.html")
	if err != nil {
		log.Println("Error parsing files", err)
		return
	}
	tmp.Execute(w, nil)
}

func AdminUsers(db *sql.DB, w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	rows, err := db.Query(
		"SELECT username, balance FROM users ORDER BY username LIMIT 8 OFFSET $1",
		offset,
	)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var u User
		rows.Scan(&u.Username, &u.Balance)
		users = append(users, u)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}