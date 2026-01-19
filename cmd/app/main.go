// cmd/app/main.go
package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"test/internal/handler"

	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}

	h := &handler.Handler{DB: db}

	http.HandleFunc("/numbers", h.AddNumber)

	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
