package main

import (
	"database/sql"

	"net/http"

	"github.com/gin-gonic/gin"

	// register the Postgres Driver for database/sql
	_ "github.com/lib/pq"
)

type TestRow struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func main() {
	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	db, err := sql.Open("postgres", "host=localhost user=postgres password=pass dbname=ivo connect_timeout=5 sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Define a simple GET endpoint
	r.GET("/test", func(c *gin.Context) {
		rows, err := db.Query("SELECT x, y FROM test")
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
		}
		records := make([]TestRow, 0)
		for rows.Next() {
			var x, y int
			err := rows.Scan(&x, &y)
			if err != nil {
				c.AbortWithError(http.StatusInternalServerError, err)
			}
			records = append(records, TestRow{
				X: x,
				Y: y,
			})
		}
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"rows": records,
		})
	})

	r.POST("/test", func(c *gin.Context) {
		var row TestRow
		err := c.ShouldBindBodyWithJSON(&row)
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
		}
	})

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	r.Run()
}
