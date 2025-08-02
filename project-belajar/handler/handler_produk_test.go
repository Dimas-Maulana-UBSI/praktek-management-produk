package handler

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"project-belajar/entity"
	mockRepo "project-belajar/mock"
	"project-belajar/service"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var produkRepository = mockRepo.RepositoryProdukMock{Mock: mock.Mock{}}
var serviceProduk = service.NewProdukService(&produkRepository)
func ProdukHandleMock(w http.ResponseWriter,r *http.Request){

	produk,err := serviceProduk.GetProduk()

	if err != nil {
		panic(err)
	}

	for _, p := range *produk {
		fmt.Fprintf(w, "ID: %s | Nama: %s | Kode: %s | Stok: %d | Harga: %d\n",
			p.Id, p.Nama, p.KodeProduk, p.Stok, p.Harga)
	}

}

func TestHandler(t *testing.T) {
	expectedProduk := []entity.Produk{
		{Id: "1", Nama: "Produk A", KodeProduk: "A001", Stok: 10, Harga: 5000},
		{Id: "2", Nama: "Produk B", KodeProduk: "B001", Stok: 20, Harga: 7500},
	}

	produkRepository.On("GetAllProduk", mock.Anything).Return(expectedProduk, nil)

	request := httptest.NewRequest(http.MethodGet, "http://localhost:8080", nil)
	recorder := httptest.NewRecorder()
	ProdukHandleMock(recorder, request)
	result := recorder.Result()
	defer result.Body.Close()

	body, _ := io.ReadAll(result.Body)

	expectedOutput := "ID: 1 | Nama: Produk A | Kode: A001 | Stok: 10 | Harga: 5000\n" +
		"ID: 2 | Nama: Produk B | Kode: B001 | Stok: 20 | Harga: 7500\n"

	// Validasi
	assert.Equal(t, http.StatusOK, result.StatusCode)
	assert.Equal(t, expectedOutput, string(body))

	// Pastikan fungsi mock dipanggil
	produkRepository.AssertExpectations(t)
}
