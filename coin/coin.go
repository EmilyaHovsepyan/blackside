package coin

import (
	"fmt"
	"net/http"
	"casino/auth"
	"database/sql"
	"html/template"
)

type CoinPageData struct {
	Username string
	Balance int
}

func CoinFlip(db *sql.DB, w http.ResponseWriter, r *http.Request){
	
	session, _ := auth.Store.Get(r, "session-user")

	username, ok := session.Values["username"].(string)

	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
	}

	var balance int 
	
	db.QueryRow("SELECT balance FROM users  WHERE username = $1", username).Scan(&balance)
	
	data := CoinPageData {
		Username : username,
		Balance : balance,
	}

	ParseHtml(w, data)
}

func ParseHtml(w http.ResponseWriter, data CoinPageData){
	tmp, err := template.ParseFiles("templates/coin.html")
	if err != nil {
		http.Error(w, "Error parsing file", http.StatusInternalServerError)
		return
	}

	fmt.Println(data)
	tmp.Execute(w, data)
}