package main

import "fmt"

type User struct {
	id       int
	username string
	balance  int
}

var loggedInUser *User

func addMoney(amount int) {
	if amount <= 0 {
		fmt.Println("Amount must be positive.")
		return
	}

	_, err := db.Exec(
		`UPDATE users SET balance = balance + $1 WHERE id = $2`,
		amount, loggedInUser.id,
	)
	if err != nil {
		fmt.Println("Error updating balance:", err)
		return
	}

	loggedInUser.balance += amount
	fmt.Printf("Added %d. New balance: %d\n", amount, loggedInUser.balance)
}

func sendMoney(amount int) {
	if amount <= 0 {
		fmt.Println("Amount must be positive.")
		return
	}
	if loggedInUser.balance < amount {
		fmt.Println("Not enough balance.")
		return
	}

	var recipientID int
	fmt.Print("Enter recipient's ID: ")
	fmt.Scan(&recipientID)

	if recipientID == loggedInUser.id {
		fmt.Println("You cannot transfer to yourself.")
		return
	}

	tx, err := db.Begin()
	if err != nil {
		fmt.Println("Transaction error:", err)
		return
	}
	defer tx.Rollback()

	var recipientUsername string
	err = tx.QueryRow(
		`SELECT username FROM users WHERE id = $1`,
		recipientID,
	).Scan(&recipientUsername)
	if err != nil {
		fmt.Println("Recipient ID not found.")
		return
	}

	_, err = tx.Exec(
		`UPDATE users SET balance = balance - $1 WHERE id = $2`,
		amount, loggedInUser.id,
	)
	if err != nil {
		fmt.Println("Error deducting balance:", err)
		return
	}

	_, err = tx.Exec(
		`UPDATE users SET balance = balance + $1 WHERE id = $2`,
		amount, recipientID,
	)
	if err != nil {
		fmt.Println("Error crediting recipient:", err)
		return
	}

	if err = tx.Commit(); err != nil {
		fmt.Println("Commit error:", err)
		return
	}

	loggedInUser.balance -= amount
	fmt.Printf("Transferred %d to %s (ID: %d). Your new balance: %d\n",
		amount, recipientUsername, recipientID, loggedInUser.balance)
}

func dashboard() {
	fmt.Printf("\n--- Logged in as: %s (ID: %d) ---\n", loggedInUser.username, loggedInUser.id)
	fmt.Println("Commands: add | pay | balance | logout")

	for {
		var cmd string
		fmt.Print("\n> ")
		fmt.Scan(&cmd)

		switch cmd {
		case "add":
			var amount int
			fmt.Print("Enter amount to add: ")
			fmt.Scan(&amount)
			addMoney(amount)

		case "pay":
			var amount int
			fmt.Print("Enter amount to send: ")
			fmt.Scan(&amount)
			sendMoney(amount)

		case "balance":
			fmt.Printf("Current Balance: %d\n", loggedInUser.balance)

		case "logout":
			fmt.Println("Logged out.")
			loggedInUser = nil
			return

		default:
			fmt.Println("Unknown command. Try: add | pay | balance | logout")
		}
	}
}
