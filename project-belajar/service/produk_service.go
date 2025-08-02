package service

import (
	"context"
	"project-belajar/entity"
	"project-belajar/repository"
)

type ProdukService struct {
	Repository repository.RepositoryProduk
}
func NewProdukService(repo repository.RepositoryProduk) *ProdukService {
	return &ProdukService{Repository: repo}
}
func (service *ProdukService) GetProduk() (*[]entity.Produk, error) {
	ctx := context.Background()
	produk, err := service.Repository.GetAllProduk(ctx)
	if err != nil {
		return nil, err
	}
	return &produk, nil
}