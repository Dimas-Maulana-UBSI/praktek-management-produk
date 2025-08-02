package main

import (
	"net/http"
	"project-belajar/database"
	"project-belajar/handler"
	"project-belajar/repository"
	"project-belajar/service"
)

func main() {
	db := database.GetConnection()
	repoProduk := repository.NewRepositoryProduk(db)
	serviceProduk := service.NewProdukService(repoProduk)
	handlerProduk := handler.NewProdukHandler(*serviceProduk)

	http.HandleFunc("/produk", handlerProduk.GetProdukHandler)
	server := http.Server{
		Addr: "localhost:8080",
	}

	server.ListenAndServe()
}
