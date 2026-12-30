package db

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	if err := godotenv.Load(); err != nil {
		panic("No '.env' file loaded.")
	}
	host := os.Getenv("HOST")
	port, _ := strconv.Atoi(os.Getenv("PORT"))
	user := os.Getenv("USER")
	password := os.Getenv("PASSWORD")
	dbName := os.Getenv("DB_NAME")

	psqlSetup := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbName)

	var err error
	DB, err = sql.Open("postgres", psqlSetup)
	if err != nil {
		panic("Could not open the database!")
	}

	if err := DB.Ping(); err != nil {
		DB.Close()
		panic(fmt.Sprintf("Could not connect to the database. %v", err))
	}

	DB.SetMaxIdleConns(5)
	DB.SetMaxOpenConns(10)

}
