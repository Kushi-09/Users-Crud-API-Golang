package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

var db *sql.DB

func main() {
	// Connection
	dsn := "postgres://postgres:srrkFY09@localhost:5432/usersdb?sslmode=disable"
	var err error
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Cannot open DB:", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("Cannot connect DB:", err)
	}
	fmt.Println("Connected to Postgres ")

	http.HandleFunc("/createuser", createUser) // POST
	http.HandleFunc("/getusers", getUsers)     // GET
	http.HandleFunc("/updateuser", updateUser) // PATCH
	http.HandleFunc("/deleteuser", deleteUser) // DELETE

	fmt.Println("Server running on http://localhost:8080 ")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
