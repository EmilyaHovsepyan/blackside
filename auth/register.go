package auth


import (
	"html/template"
	"database/sql"
	"net/http"
	_"fmt"
)


func RegisterHandler(db *sql.DB, w http.ResponseWriter, r *http.Request){
	if r.Method == http.MethodGet {
		tmp, err := template.ParseFiles("templates/register.html")
		if err != nil {
			http.Error(w, "Template not found", http.StatusInternalServerError)
			return
		}

		tmp.Execute(w, nil)
		return
	}

	if r.Method == http.MethodPost {
		r.ParseForm()

		fullname := r.FormValue("fullname")
		username := r.FormValue("username")
		password := r.FormValue("password")
		confirm_password := r.FormValue("confirm_password")

		// fmt.Println(username, password, fullname, confirm_password)

		if CheckUserValid(w, r, fullname, username, password, confirm_password) {
			_, err := db.Exec("INSERT INTO users(fullname, username, password_hash) VALUES ($1, $2, $3)",
			fullname, username, password, 
			)
			if err != nil {
				http.Error(w, "Failed to insert user", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/signin", http.StatusFound)
		}
	}
}


func CheckUserValid(w http.ResponseWriter, r *http.Request, fullname, username, password, password_confirm string) bool {

	if password != password_confirm {
		http.Error(w, "The passwords dont match", http.StatusBadRequest)
		return false
	}

	if fullname == "" || username == "" || password == "" || password_confirm == ""{
		http.Error(w, "Fill in all the fields", http.StatusBadRequest)
		return false
	}

	return true
}	