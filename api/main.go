package main

import (
	"log"
	"net/http"

	"github.com/santana-junior/sistema-pedidos-go/internal/handler"
	"github.com/santana-junior/sistema-pedidos-go/internal/repository"
	"github.com/santana-junior/sistema-pedidos-go/internal/service"
)

func main() {
	repo := repository.NewUserRepository()
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", h.GetUsers)
	mux.HandleFunc("GET /users/{id}", h.GetUserByID)

	addr := ":8080"
	log.Printf("Servidor rodando em http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
