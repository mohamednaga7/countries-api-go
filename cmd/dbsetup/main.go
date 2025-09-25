package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"countries_api/pkg/models"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Get the project root directory using runtime.Caller
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("No caller information")
	}
	projectRoot := filepath.Join(filepath.Dir(filename), "../..")
	
	// Open database connection
	dbPath := filepath.Join(projectRoot, "countries_cities.db")
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Drop existing tables if they exist
	_, err = db.Exec(`DROP TABLE IF EXISTS cities`)
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(`DROP TABLE IF EXISTS countries`)
	if err != nil {
		log.Fatal(err)
	}

	// Create countries table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS countries (
			code TEXT PRIMARY KEY,
			name TEXT NOT NULL
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	// Create cities table
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS cities (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			lat TEXT NOT NULL,
			lng TEXT NOT NULL,
			country TEXT NOT NULL,
			admin1 TEXT,
			admin2 TEXT,
			FOREIGN KEY (country) REFERENCES countries(code)
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	// Read countries data
	countriesFile := filepath.Join(projectRoot, "countries.json")
	countriesData, err := os.ReadFile(countriesFile)
	if err != nil {
		log.Fatal(err)
	}

	var countries []models.Country
	if err := json.Unmarshal(countriesData, &countries); err != nil {
		log.Fatal(err)
	}

	// Begin transaction for countries
	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}

	// Prepare countries insert statement
	stmt, err := tx.Prepare("INSERT INTO countries (code, name) VALUES (?, ?)")
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}
	defer stmt.Close()

	// Insert countries
	for _, country := range countries {
		_, err := stmt.Exec(country.Code, country.Name)
		if err != nil {
			tx.Rollback()
			log.Fatal(err)
		}
	}

	// Commit countries transaction
	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}

	// Read cities data
	citiesFile := filepath.Join(projectRoot, "cities.json")
	citiesData, err := os.ReadFile(citiesFile)
	if err != nil {
		log.Fatal(err)
	}

	var cities []models.City
	if err := json.Unmarshal(citiesData, &cities); err != nil {
		log.Fatal(err)
	}

	// Begin transaction for cities
	tx, err = db.Begin()
	if err != nil {
		log.Fatal(err)
	}

	// Prepare cities insert statement
	stmt, err = tx.Prepare(`
		INSERT INTO cities (name, lat, lng, country, admin1, admin2)
		VALUES (?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		tx.Rollback()
		log.Fatal(err)
	}

	// Insert cities
	for _, city := range cities {
		_, err := stmt.Exec(
			city.Name,
			city.Lat,
			city.Lng,
			city.Country,
			city.Admin1,
			city.Admin2,
		)
		if err != nil {
			tx.Rollback()
			log.Fatal(err)
		}
	}

	// Commit cities transaction
	if err := tx.Commit(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Database created successfully!")
}
