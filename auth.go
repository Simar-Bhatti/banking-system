package main

import (
	"database/sql"
	"fmt"
	"math/rand"
)

func generateID() int {
	for {
		id := rand.Intn(9000) + 1000
		var exists bool
		db.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, id).Scan(&exists)
		if !exists {
			return id
		}
	}
}

func register() {
	var username, password string
	fmt.Print("Enter username: ")
	fmt.Scan(&username)
	fmt.Print("Enter password: ")
	fmt.Scan(&password)

	id := generateID()
	_, err := db.Exec(
		`INSERT INTO users (id, username, password, balance) VALUES ($1, $2, $3, 0)`,
		id, username, password,
	)
	if err != nil {
		fmt.Println("Username already taken or error:", err)
		return
	}

	fmt.Printf("Registered successfully! Your unique ID is: %d\n", id)
}

func login() {
	var username, password string
	fmt.Print("Enter username: ")
	fmt.Scan(&username)
	fmt.Print("Enter password: ")
	fmt.Scan(&password)

	var id, balance int
	var dbPassword string
	err := db.QueryRow(
		`SELECT id, password, balance FROM users WHERE username = $1`,
		username,
	).Scan(&id, &dbPassword, &balance)

	if err == sql.ErrNoRows || dbPassword != password {
		fmt.Println("Invalid username or password.")
		return
	}
	if err != nil {
		fmt.Println("Login error:", err)
		return
	}

	loggedInUser = &User{id: id, username: username, balance: balance}
	fmt.Printf("Welcome, %s! Your ID: %d | Balance: %d\n", username, id, balance)
}
