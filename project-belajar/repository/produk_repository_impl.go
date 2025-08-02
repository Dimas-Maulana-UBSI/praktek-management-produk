package repository

import (
	"context"
	"database/sql"
	"project-belajar/entity"
)

type RepositoryProdukImpl struct {
	DB *sql.DB
}

func NewRepositoryProduk(db *sql.DB) RepositoryProduk {
	return &RepositoryProdukImpl{DB: db}
}

func (repository RepositoryProdukImpl) GetAllProduk (ctx context.Context)([]entity.Produk,error){
	script := "SELECT id,nama,kodeproduk,stok,harga FROM PRODUK"
	result,err := repository.DB.QueryContext(ctx,script)
	defer result.Close()
	if err != nil {
		panic(err)
	}
	produks := []entity.Produk{}

	for result.Next(){
		produk := entity.Produk{}
		result.Scan(&produk.Id,&produk.Nama,&produk.KodeProduk,&produk.Stok,&produk.Harga)
		produks = append(produks, produk)
	}

	return produks,nil
	
}