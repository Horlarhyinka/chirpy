package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"

	"github.com/Horlarhyinka/chirpy/internal/config"
	"github.com/Horlarhyinka/chirpy/internal/database"
	"github.com/Horlarhyinka/chirpy/internal/router"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)


func main() {

	godotenv.Load(".env")
	dbUrl := os.Getenv("DB_URL")
	db, err := sql.Open("postgres",dbUrl); if err != nil{
		fmt.Println("Unable to start database:", err)
		os.Exit(1)
		return
	}
	dbQueries := database.New(db)
	
	mux := http.NewServeMux()
	apiConfig := config.ApiConfig{
		Db: dbQueries,
		Platform: os.Getenv("PLATFORM"),
		AuthContextKey: config.ContextKey("User"),
	}
	router.Configure(&apiConfig, mux)
	server := http.Server{
		Handler: mux,
		Addr:    ":8080",
	}
	server.ListenAndServe()
}
