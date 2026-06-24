# ♠ Blackside

A real-time casino coin flip game. Pick a side, place your bet, watch it spin.
Built with Go, WebSockets, and PostgreSQL — no frameworks, no fluff.

---

## Stack

- **Backend** — Go (net/http, gorilla/websocket)
- **Database** — PostgreSQL
- **Auth** — gorilla/sessions (cookie-based)
- **Frontend** — Vanilla JS, HTML/CSS

---

## Features

- Coin flip game with real-time WebSocket communication
- Session-based authentication (register / sign in)
- Balance tracking persisted in PostgreSQL
- Admin panel with infinite scroll player list
- Live admin view — watch any player's bets in real time

---

---

## Getting Started

**1. Clone**
```bash
git clone https://github.com/yourname/blackside
cd blackside
```

**2. Set up the database**
```sql
CREATE TABLE users (
  username TEXT PRIMARY KEY,
  password TEXT NOT NULL,
  balance  INT  NOT NULL DEFAULT 1000
);
```

**3. Run**
```bash
go run main.go
```

Open `http://localhost:8080`

---

## How It Works

1. Player registers and gets $1000 starting balance
2. Player picks heads (R) or tails (W) and places a bet
3. Coin animates client-side — result sent to server over WebSocket
4. Server validates, updates balance in DB, sends result back
5. Admin can watch any live player's bets in real time

---

## Admin Panel

`/admin` — paginated player list, 8 per scroll  
`/admin/user/:username` — live bet feed for that player

---
