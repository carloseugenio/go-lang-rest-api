package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var (
	DBInstance *sql.DB
	ctx        context.Context
)

// Initializes a new connection with the file database,
// create a new one if it does not exist and create the
// tables if they are not present.
// Returns a pointer to this instace.
func Init() *sql.DB {
	DBInstance, err := sql.Open("sqlite3", "./api.db")
	// Enable foreign keys immediately after connecting
	DBInstance.Exec("PRAGMA foreign_keys = ON;")
	if err != nil {
		log.Println("Error connecting to database: ", err.Error())
		panic("Could not connect to database")
	}

	DBInstance.SetMaxOpenConns(10)
	DBInstance.SetConnMaxIdleTime(2)

	statistics := DBInstance.Stats()
	log.Println(statistics)
	createSchema(DBInstance)

	// defer DBInstance.Close()

	return DBInstance
}

func createSchema(dbInstance *sql.DB) {
	createTables := `
		CREATE TABLE IF NOT EXISTS events (
			id INTEGER PRIMARY KEY AUTOINCREMENT, 
			name TEXT NOT NULL,
			description TEXT NOT NULL, 
			location TEXT NOT NULL, 
			date_time DATETIME NOT NULL,
			user_id INTEGER,
			FOREIGN KEY (user_id) REFERENCES users (id)
		);

		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT, 
			name TEXT NOT NULL,
			login TEXT NOT NULL UNIQUE,
			password TEXT NOT NULL
		);

		CREATE INDEX IF NOT EXISTS idx_events_user_id ON events(user_id);
	`

	log.Println("DBInstance. Create table. DbInstance: ", dbInstance)
	_, err := dbInstance.Exec(createTables)

	if err != nil {
		log.Printf("%q: %s\n", err, createTables)
		panic("Cannot create tables")
	}

}

// Test example from SQLite site
func testDB(db *sql.DB) {
	sqlStmt := `
	create table foo (id integer not null primary key, name text);
	delete from foo;
	`
	_, err := db.Exec(sqlStmt)
	if err != nil {
		log.Printf("%q: %s\n", err, sqlStmt)
		return
	}

	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	stmt, err := tx.Prepare("insert into foo(id, name) values(?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()
	for i := 0; i < 100; i++ {
		_, err = stmt.Exec(i, fmt.Sprintf("こんにちは世界%03d", i))
		if err != nil {
			log.Fatal(err)
		}
	}
	err = tx.Commit()
	if err != nil {
		log.Fatal(err)
	}

	rows, err := db.Query("select id, name from foo")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var name string
		err = rows.Scan(&id, &name)
		if err != nil {
			log.Fatal(err)
		}
		log.Println(id, name)
	}
	err = rows.Err()
	if err != nil {
		log.Fatal(err)
	}

	stmt, err = db.Prepare("select name from foo where id = ?")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()
	var name string
	err = stmt.QueryRow("3").Scan(&name)
	if err != nil {
		log.Fatal(err)
	}
	log.Println(name)

	_, err = db.Exec("delete from foo")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec("insert into foo(id, name) values(1, 'foo'), (2, 'bar'), (3, 'baz')")
	if err != nil {
		log.Fatal(err)
	}

	rows, err = db.Query("select id, name from foo")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var name string
		err = rows.Scan(&id, &name)
		if err != nil {
			log.Fatal(err)
		}
		log.Println(id, name)
	}
	err = rows.Err()
	if err != nil {
		log.Fatal(err)
	}
}
