package main

import (
	"bufio"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

var in = bufio.NewScanner(os.Stdin)

func ask(label string) string {
	fmt.Print(label)
	if !in.Scan() {
		fmt.Println("\nBye.")
		os.Exit(0)
	}
	return strings.TrimSpace(in.Text())
}

func openDB() (*sql.DB, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", filepath.Join(home, "userMGT-data.db"))
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
                id    INTEGER PRIMARY KEY AUTOINCREMENT,
                name  TEXT NOT NULL,
                email TEXT NOT NULL,
                memo  TEXT NOT NULL DEFAULT ''
        )`)
	return db, err
}

func addUser(db *sql.DB) error {
	name := ask("Name: ")
	email := ask("Email: ")
	memo := ask("Memo: ")
	if name == "" || email == "" {
		fmt.Println("ERR: So... Name or Email address has not been entered....")
		return nil
	}
	if !strings.EqualFold(ask("Join?[y/n]: "), "y") {
		fmt.Println("n.....? REJECTING!!")
		return nil
	}

	res, err := db.Exec(
		`INSERT INTO users (name, email, memo) VALUES (?, ?, ?)`,
		name, email, memo)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	fmt.Printf("It made the list...(^-^) [id: %d]\n", id)
	return nil
}

func searchUsers(db *sql.DB) error {
	word := ask("Search (leave blank for All_list): ")

	rows, err := db.Query(
		`SELECT id, name, email, memo FROM users
                 WHERE CAST(id AS TEXT) LIKE '%' || ?1 || '%'
                    OR name  LIKE '%' || ?1 || '%'
                    OR email LIKE '%' || ?1 || '%'
                    OR memo  LIKE '%' || ?1 || '%'
                 ORDER BY id`,
		word)
	if err != nil {
		return err
	}
	defer rows.Close()

	found := false
	for rows.Next() {
		var id int64
		var name, email, memo string
		if err := rows.Scan(&id, &name, &email, &memo); err != nil {
			return err
		}
		fmt.Printf("ID:%4d | NAME:%s | EMAIL:%s | MEMO:%s\n", id, name, email, memo)
		found = true
	}
	if !found {
		fmt.Println("not found...(T-T)")
	}
	return rows.Err()
}

func main() {
	db, err := openDB()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	for {
		var err error
		switch ask("\n[1] Record, [2] Search, [q] Quit(Exit)\n> ") {
		case "1":
			err = addUser(db)
		case "2":
			err = searchUsers(db)
		case "q":
			fmt.Println("Bye.")
			return
		default:
			fmt.Println("Enter one of these -> 1 or 2 or q")
		}
		if err != nil {
			fmt.Println("ERR:", err)
		}
	}
}
