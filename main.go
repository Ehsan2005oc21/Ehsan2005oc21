package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite" 
)

var reader = bufio.NewReader(os.Stdin)

func ask(prompt string) string {
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text) 
}
//Ai used here, sorry!!
func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "users.db")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		email TEXT NOT NULL,
		password_hash TEXT NOT NULL 
	)`) //don't know anything about this mohandes$
	if err != nil {
		return nil, err
	}

	return db, nil
}
//registration
func register(db *sql.DB) {
	fmt.Println("\n--- Register ---")
	username := ask("Username: ")
	email := ask("Email: ")
	password := ask("Password: ")

	if username == "" || email == "" || password == "" {
		fmt.Println("All fields are required.")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	_, err = db.Exec("INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)", //and here i asked Ai
		username, email, string(hash))
	if err != nil {
		fmt.Println("Registration failed (username may already exist).")
		return
	}
	fmt.Println("Registration successful!")
}
//login
func login(db *sql.DB) {
	fmt.Println("\n--- Login ---")
	username := ask("Username: ")
	email := ask("Email: ")
	password := ask("Password: ")

	var hash string
	err := db.QueryRow("SELECT password_hash FROM users WHERE username = ? AND email = ?",
		username, email).Scan(&hash)
	if err != nil {
		fmt.Println("try again login fail")
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		fmt.Println("try again login fail")
		return
	}

	fmt.Printf("Login successful! Welcome, %s\n", username)
}
//database usage
func main() {
	db, err := initDB()
	if err != nil {
		fmt.Println("Database error:", err)
		return
	}
	defer db.Close()

	for {
		fmt.Println("\n1) Login\n2) Register\n3) Exit")
		switch ask("Choose: ") {
		case "1":
			login(db)
		case "2":
			register(db)
		case "3":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

//from line 40-110, I know what happened, but before that, I don't have any idea
