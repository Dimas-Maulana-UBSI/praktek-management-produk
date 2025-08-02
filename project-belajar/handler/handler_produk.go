package handler

import (
	"fmt"
	"net/http"
	"project-belajar/service"
)

type ProdukHandler struct {
	Handler service.ProdukService
}

func NewProdukHandler(service service.ProdukService) *ProdukHandler {
	return &ProdukHandler{service}
}

func (h *ProdukHandler)GetProdukHandler(w http.ResponseWriter,r *http.Request){
	

	produk,err := h.Handler.GetProduk()

	if err != nil {
		panic(err)
	}

	for _, p := range *produk {
		fmt.Fprintf(w, "ID: %s | Nama: %s | Kode: %s | Stok: %d | Harga: %d\n",
			p.Id, p.Nama, p.KodeProduk, p.Stok, p.Harga)
	}

}