package main

import (
	"database/sql"
	"fmt"
	"os"

	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"

	// register the Postgres Driver for database/sql
	_ "github.com/lib/pq"
)

type TestRow struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type DBConfig struct {
	Host     string
	Database string
	Username string
	Password string
}

func (config *DBConfig) DBConfigString() string {
	// username = postgres
	// password = pass
	// dbname = ivo
	// host = localhost
	return fmt.Sprintf("host=%s dbname=%s user=%s password=%s connect_timeout=5 sslmode=disable",
		config.Host, config.Database, config.Username, config.Password)
}

type EnvGetter interface {
	Getenv(string) string
}

type OsEnvGetter struct{}

func (OsEnvGetter) Getenv(name string) string {
	return os.Getenv(name)
}

func ProvideOsEnvGetter() EnvGetter {
	return OsEnvGetter{}
}

type OsArgs []string

func ProvideOsArgs() OsArgs {
	return OsArgs(os.Args)
}

func NewDBConfig(args OsArgs, env EnvGetter) (*DBConfig, error) {
	dbHost := env.Getenv("DB_HOST")
	if dbHost == "" {
		return nil, fmt.Errorf("empty DB_HOST")
	}
	dbName := env.Getenv("DB_NAME")
	if dbName == "" {
		return nil, fmt.Errorf("empty DB_NAME")
	}

	if len(args) != 3 {
		return nil, fmt.Errorf("unexpected number of arguments, got %d", len(args))
	}

	userName := args[1]
	password := args[2]

	if userName == "" {
		return nil, fmt.Errorf("empty username")
	}

	if password == "" {
		return nil, fmt.Errorf("empty password")
	}

	config := &DBConfig{
		Database: dbName,
		Host:     dbHost,
		Username: userName,
		Password: password,
	}

	return config, nil
}

func ProvidePostgresDB(config *DBConfig) (*sql.DB, error) {
	db, err := sql.Open("postgres", config.DBConfigString())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Posgres: %w", err)
	}
	return db, nil
}

func RunServer(db *sql.DB) {
	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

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

func main() {
	dbModule := fx.Module(
		"database",
		fx.Provide(ProvideOsArgs),
		fx.Provide(ProvideOsEnvGetter),
		fx.Provide(NewDBConfig),
		fx.Provide(ProvidePostgresDB),
	)

	app := fx.New(
		dbModule,
		fx.Invoke(RunServer),
	)

	app.Run()

	// defer db.Close()
}
