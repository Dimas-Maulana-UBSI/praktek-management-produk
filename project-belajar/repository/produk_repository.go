package repository

import (
	"context"
	"project-belajar/entity"
)

type RepositoryProduk interface {
	GetAllProduk(context.Context)([]entity.Produk,error)
}