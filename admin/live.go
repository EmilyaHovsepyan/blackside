package admin


import (
	"net/http"
	"html/template"
)
func Livepage(w http.ResponseWriter, r *http.Request){
	username := r.URL.Query().Get("username")

	tmp, err := template.ParseFiles("templates/live.html")

    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

	tmp.Execute(w, map[string]string{
		"Username":username,
	})
}