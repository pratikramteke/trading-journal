package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func signupHandler(w http.ResponseWriter, r *http.Request) {
	var user User
	json.NewDecoder(r.Body).Decode(&user)
	_, err := db.Exec(context.Background(),
		"INSERT INTO users(name, email, password) VALUES($1, $2, $3)",
		user.Name, user.Email, user.Password,
	)

	if err != nil {
		http.Error(w, `{"error":"User exists or error"}`, 400)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Signup successful",
	})
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	var user User
	json.NewDecoder(r.Body).Decode(&user)

	var id int
	err := db.QueryRow(context.Background(),
		"SELECT id FROM users WHERE email=$1 AND password=$2",
		user.Email, user.Password,
	).Scan(&id)

	if err != nil {
		http.Error(w, `{"error":"Invalid credentials"}`, 401)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Login successful",
	})
}

func tradesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var t Trade
		json.NewDecoder(r.Body).Decode(&t)
		fmt.Println(t)

		_, err := db.Exec(context.Background(),
			`INSERT INTO trades(user_id, symbol,type, entry_price, exit_price, quantity,pnl)
			 VALUES($1, $2, $3, $4, $5,$6,$7)`,
			38, t.Symbol, t.Type, t.EntryPrice, t.ExitPrice, t.Quantity, t.Pnl,
		)

		if err != nil {
			http.Error(w, `{"error":"Error saving trade"}`, 500)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Trade added",
		})
		return
	}

	if r.Method == "GET" {
		rows, err := db.Query(context.Background(),
			"SELECT id, symbol, entry_price, exit_price, quantity FROM trades WHERE user_id=$1",
			38,
		)
		if err != nil {
			http.Error(w, `{"error":"Error fetching trade"}`, 500)

			return
		}
		defer rows.Close()

		var trades []Trade

		for rows.Next() {
			var t Trade
			rows.Scan(&t.ID, &t.Symbol, &t.EntryPrice, &t.ExitPrice, &t.Quantity)

			t.Pnl = (t.ExitPrice - t.EntryPrice) * t.Quantity

			trades = append(trades, t)
		}

		json.NewEncoder(w).Encode(trades)
	}
}
