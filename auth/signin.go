package auth

import (
	"fmt"
	"net/http"
	"html/template"
	"database/sql"
	"github.com/gorilla/sessions"
)

var Store = sessions.NewCookieStore([]byte("something-very-secret"))

func SignInHandler(db *sql.DB, w http.ResponseWriter, r *http.Request){
	if r.Method == http.MethodGet {
		tmp, err := template.ParseFiles("templates/signin.html")

		if err != nil {
			http.Error(w, "Failed parsing files", http.StatusInternalServerError)
		}
		tmp.Execute(w, nil)
		return
	}


	if r.Method == http.MethodPost {
		r.ParseForm()

		username := r.FormValue("username")
		password := r.FormValue("password")


		if CheckUser(db, w, username, password){
			session, _ := Store.Get(r, "session-user")

			session.Values["username"] = username
			session.Values["authenticated"] = true

			session.Options = &sessions.Options{
				Path:     "/",
				MaxAge:   86400 * 7, // 7 or
				HttpOnly: true,
			}

			err := session.Save(r, w)

			if err != nil {
				http.Error(w, "Session save error", http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, "/home", http.StatusSeeOther)
			return
		} else {
			fmt.Println("something went wrong 2")
			http.Error(w, "User is not valid", http.StatusBadRequest)
		}
	}
}

func CheckUser(db *sql.DB, w http.ResponseWriter, username, password string) bool{

	fmt.Println("asasasin ")

	fmt.Println(username, password)
	var dbpass string

	err:= db.QueryRow("SELECT password_hash FROM users WHERE username = $1", username).Scan(&dbpass)


	if err != nil {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return false
	}

	if password != dbpass {
		http.Error(w, "Wrong Password", http.StatusUnauthorized) 
		return false
	}
	return true
}