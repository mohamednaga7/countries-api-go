package main

import (
	"database/sql"
	"log"
	"net/http"
	"path/filepath"
	"runtime"
	"strconv"

	"countries_api/pkg/models"

	"github.com/gin-gonic/gin"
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

	router := gin.Default()

	// Add CORS middleware
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Expose-Headers", "Content-Length")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// GET /countries - Get all countries
	router.GET("/countries", func(c *gin.Context) {
		rows, err := db.Query("SELECT code, name FROM countries ORDER BY name")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var countries []models.Country
		for rows.Next() {
			var country models.Country
			if err := rows.Scan(&country.Code, &country.Name); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			countries = append(countries, country)
		}

		c.JSON(http.StatusOK, countries)
	})

	// GET /cities - Get all cities with pagination
	router.GET("/cities", func(c *gin.Context) {
		// Parse pagination parameters
		pageStr := c.DefaultQuery("page", "1")
		limitStr := c.DefaultQuery("limit", "100")
		page, err := strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			page = 1
		}
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 || limit > 1000 {
			limit = 100
		}
		offset := (page - 1) * limit

		query := `
			SELECT id, name, lat, lng, country, admin1, admin2
			FROM cities
			ORDER BY name
			LIMIT ? OFFSET ?
		`
		rows, err := db.Query(query, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var cities []models.City
		for rows.Next() {
			var city models.City
			if err := rows.Scan(&city.ID, &city.Name, &city.Lat, &city.Lng, &city.Country, &city.Admin1, &city.Admin2); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			cities = append(cities, city)
		}

		// Get total count
		var total int
		err = db.QueryRow("SELECT COUNT(*) FROM cities").Scan(&total)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Calculate pagination metadata
		totalPages := (total + limit - 1) / limit
		nextPage := page + 1
		prevPage := page - 1
		if nextPage > totalPages {
			nextPage = 0
		}
		if prevPage < 1 {
			prevPage = 0
		}

		c.JSON(http.StatusOK, gin.H{
			"metadata": gin.H{
				"total": total,
				"page": page,
				"per_page": limit,
				"total_pages": totalPages,
				"next_page": nextPage,
				"prev_page": prevPage,
			},
			"cities": cities,
		})
	})

	// GET /countries/:code/cities - Get all cities for a specific country
	router.GET("/countries/:code/cities", func(c *gin.Context) {
		countryCode := c.Param("code")
		// Parse pagination parameters
		pageStr := c.DefaultQuery("page", "1")
		limitStr := c.DefaultQuery("limit", "100")
		page, err := strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			page = 1
		}
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 || limit > 1000 {
			limit = 100
		}
		offset := (page - 1) * limit

		// First verify if country exists
		var countryName string
		err = db.QueryRow("SELECT name FROM countries WHERE code = ?", countryCode).Scan(&countryName)
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Country not found"})
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		query := `
			SELECT id, name, lat, lng, country, admin1, admin2
			FROM cities
			WHERE country = ?
			ORDER BY name
			LIMIT ? OFFSET ?
		`
		rows, err := db.Query(query, countryCode, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		var cities []models.City
		for rows.Next() {
			var city models.City
			if err := rows.Scan(&city.ID, &city.Name, &city.Lat, &city.Lng, &city.Country, &city.Admin1, &city.Admin2); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			cities = append(cities, city)
		}

		// Get total count for this country
		var total int
		err = db.QueryRow("SELECT COUNT(*) FROM cities WHERE country = ?", countryCode).Scan(&total)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Calculate pagination metadata
		totalPages := (total + limit - 1) / limit
		nextPage := page + 1
		prevPage := page - 1
		if nextPage > totalPages {
			nextPage = 0
		}
		if prevPage < 1 {
			prevPage = 0
		}

		c.JSON(http.StatusOK, gin.H{
			"country": gin.H{
				"code": countryCode,
				"name": countryName,
			},
			"metadata": gin.H{
				"total": total,
				"page": page,
				"per_page": limit,
				"total_pages": totalPages,
				"next_page": nextPage,
				"prev_page": prevPage,
			},
			"cities": cities,
		})
	})

	log.Println("Server starting on http://localhost:8080")
	router.Run(":8080")
}
