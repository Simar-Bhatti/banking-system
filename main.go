package main

import "fmt"

func main() {
	initDB()
	defer db.Close()

	fmt.Println("Welcome to Jatt da Bank")
	fmt.Println("Commands: register | login | quit")

	for {
		var cmd string
		fmt.Print("\n> ")
		fmt.Scan(&cmd)

		switch cmd {
		case "register":
			register()
		case "login":
			login()
			if loggedInUser != nil {
				dashboard()
			}
		case "quit":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Unknown command. Try: register | login | quit")
		}
	}
}
