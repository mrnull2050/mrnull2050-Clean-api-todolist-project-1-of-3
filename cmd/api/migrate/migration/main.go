package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate"
	"github.com/golang-migrate/migrate/database/sqlite3"
	"github.com/golang-migrate/migrate/source/file"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("error of the Args!!!")
	}
	fmt.Print("1")
	direction := os.Args[1]

	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal("error while opening database {sqlite-3}")

	}
	wd, _ := os.Getwd()
	fmt.Println("Working Directory:", wd)
	fmt.Print("2")

	defer db.Close()
	instace, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		log.Fatal(err)

	}
	fmt.Print("3")

	fsrc, err := (&file.File{}).Open("cmd/migrate/migration")
	if err != nil {
		log.Fatal("error while getting file src")

	}
	fmt.Print("4")

	migrate, err := migrate.NewWithInstance(
		"file",
		fsrc,
		"sqlite3",
		instace,
	)

	if err != nil {
		log.Fatal("error while making new instance!!!!")
	}
	fmt.Print("5")
	switch direction {
	case "up":
		if err := migrate.Up(); err != nil {
			log.Fatal(err)

		}
	case "down":
		if err := migrate.Down(); err != nil {
			log.Fatal("error while get database down")

		}
	default:
		fmt.Print("invalid command please use UP or Down!!!")
	}

}
