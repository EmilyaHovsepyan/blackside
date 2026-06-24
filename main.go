package main 


import (
	"casino/auth"
	"casino/coin"
	"casino/websocket"
	"casino/admin"
	"net/http"
	"database/sql"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

func ConnectToDB(){
	var err error
	db, err = sql.Open("pgx", "host=localhost port=5432 user=emmy dbname=casino sslmode=disable")
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	err = db.Ping()
	if err != nil {
		fmt.Println("could not connect:", err)
		return
	}

	fmt.Println("connected to database!")
}

func main(){
	ConnectToDB()
	mux := http.NewServeMux()

	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {

        auth.RegisterHandler(db, w, r)

    })
	mux.HandleFunc("/signin", func(w http.ResponseWriter, r *http.Request) {
		auth.SignInHandler(db, w, r)
	})

	mux.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		coin.CoinFlip(db, w, r)
	})

	mux.HandleFunc("/ws/", func(w http.ResponseWriter, r *http.Request) {
		ws.WSHandler(db, w, r)
	})

	mux.HandleFunc("/admin", func(w http.ResponseWriter, r *http.Request) {
		admin.AdminPanel(db, w, r)
	})

	mux.HandleFunc("/admin/users", func(w http.ResponseWriter, r *http.Request) {
    	admin.AdminUsers(db, w, r)
	})

	mux.HandleFunc("/userlive", admin.Livepage)
	http.ListenAndServe(":8080", mux)
}