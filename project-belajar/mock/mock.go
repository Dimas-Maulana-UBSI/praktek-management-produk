package mockRepo

import (
	"context"
	"project-belajar/entity"
	"github.com/stretchr/testify/mock"
)

// Pastikan nama struct unik, misalnya:
type RepositoryProdukMock struct {
	mock.Mock
}

// Implementasi dari interface RepositoryProduk
func (m *RepositoryProdukMock) GetAllProduk(ctx context.Context) ([]entity.Produk, error) {
	args := m.Called(ctx)

	// casting hasil return ke tipe yang sesuai
	return args.Get(0).([]entity.Produk), args.Error(1)
}
