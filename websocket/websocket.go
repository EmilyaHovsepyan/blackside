package ws

import (
	"github.com/gorilla/websocket"
	"encoding/json"
	"database/sql"
	"casino/auth"
	"net/http"
	"log"
	"fmt"
)


var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var rooms = make(map[string]map[*websocket.Conn]bool)

type BetRequest struct {
	CoinResult string `json:"coinresult"`
	UserPick string `json:"userpick"`
	Bet int `json:"bet"`
}


func WSHandler(db *sql.DB, w http.ResponseWriter, r *http.Request) {

	username := GetUsername(w, r)

	room := r.URL.Path[len("/ws/"):]
	
	fmt.Println("BAREV AREV ")
	
	conn, err := upgrader.Upgrade(w, r, nil)
	
	// log.Println("WS Request from:", r.RemoteAddr)
	// log.Println("Origin:", r.Header.Get("Origin"))
	// log.Println("Cookie header:", r.Header.Get("Cookie"))

	if rooms[room] == nil {
		rooms[room] = make(map[*websocket.Conn]bool)
	}
	rooms[room][conn] = true

	if err != nil {
		log.Println("upgrade error:", err)
		return
	}
	

	defer func(){
		delete(rooms[room], conn)
		conn.Close()
	}()


	defer conn.Close()

	for {
		_, msg, err := conn.ReadMessage()

		if err != nil {
			log.Println("client disconnected", err)
			break
		}

		var req BetRequest

		err = json.Unmarshal(msg, &req)

		if err != nil {
			log.Println(err)
			continue
		}

		log.Println("coinres", req.CoinResult)
		log.Println("userpicked", req.UserPick)
		log.Println("bet", req.Bet)

		bet := req.Bet
		
		var balance int
		var weWon = DetermineWin(req.CoinResult, req.UserPick)
		// if !weWon {
		// 	return
		// }
		// weWon = true
		if weWon{
			fmt.Println("you won :)")
			fmt.Println(username)
			db.QueryRow("UPDATE users SET balance = balance + $1 WHERE username = $2 RETURNING balance", 
			bet, 
			username,
			).Scan(&balance)
			fmt.Printf("Our win is %d", balance)
		} else {
			fmt.Println("you lost :()")
			db.QueryRow("UPDATE users SET balance = balance - $1 WHERE username = $2 RETURNING balance", 
			bet,
			username,
			).Scan(&balance)
		}

		conn.WriteJSON(map[string]any {
			"type": "bet_result",
			"balance": balance,
			"bet" : bet,
			"won": weWon,
		})

		for client := range rooms[room] {
			err := client.WriteJSON(map[string]any{
				"type" : "room_player",
				"balance" : balance,
				"bet" : bet,
				"won":weWon,
			})


			if err != nil {
				client.Close()
				delete(rooms[room], client)
			}
		}
	}
}


func DetermineWin(result, pick string) bool {
	if result == pick {
		return true
	}

	return false
}


func GetUsername(w http.ResponseWriter, r *http.Request) string {
    session, err := auth.Store.Get(r, "session-user")
    if err != nil {
        log.Println("session decode error:", err)
        return ""
    }
    username, ok := session.Values["username"]
    if !ok {
        log.Println("username key not found")
        return ""
    }
    return username.(string)
}