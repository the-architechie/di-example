package main

import (
	"github.com/the-architechie/di-example/adaptors/database/sqlite"
	httpadaptor "github.com/the-architechie/di-example/adaptors/http"
	"github.com/the-architechie/di-example/service"
	"log"
	"net/http"
)

func main() {
	db, err := sqlite.New("users.db")
	if err != nil {
		log.Fatal(err)
	}
	repo := sqlite.NewUserRepository(db)
	service := service.NewUserService(repo)
	handler := httpadaptor.New(service)
	log.Println("listening on port 8080")
	http.Handle("/user", handler)
	log.Fatal(http.ListenAndServe(":8080", handler))
}
