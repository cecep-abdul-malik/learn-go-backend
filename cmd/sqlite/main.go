package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

func main() {
	name := flag.String("name", "", "insert new row with `name`")
	flag.Parse()

	db, err := sql.Open("sqlite", "file:app.db?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users
	(id INTEGER PRIMARY KEY, name TEXT NOT NULL)`)
	if err != nil {
		log.Fatal(err)
	}

	if *name != "" {
		if _, err = db.Exec(`INSERT INTO users (name) VALUES (?)`, *name); err != nil {
			log.Fatal(err)
		}
	}

	rows, err := db.Query(`SELECT * FROM users`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var (
			id   int
			name string
		)
		if err := rows.Scan(&id, &name); err != nil {
			panic(err)
		}
		fmt.Printf("{ id: %d, name: %s }\n", id, name)
	}
	if err := rows.Err(); err != nil {
		panic(err)
	}
}
