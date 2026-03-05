package service

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"server/internal/logger"
	"server/internal/models"
	"server/internal/repository"
	"strings"
)

type Service struct {
	repo   *repository.Repository
	logger *logger.ZapLogger
}

func NewService(repo *repository.Repository, logger *logger.ZapLogger) *Service {
	return &Service{repo: repo, logger: logger}
}

func getImageTypeFromData(dataURL string) (string, error) {
	// Пример: "data:image/jpeg;base64,/9j/4AAQSkZJRg..."

	if !strings.HasPrefix(dataURL, "data:image/") {
		return "", fmt.Errorf("not a data URL image")
	}

	start := len("data:image/")
	end := strings.Index(dataURL, ";base64,")
	if end == -1 {
		return "", fmt.Errorf("invalid data URL format")
	}

	imageType := dataURL[start:end]
	return imageType, nil
}

func (s *Service) CreateProduct(ctx context.Context, prod *models.ProductsDTO) (*models.Products, error) {
	err := prod.Validate()
	if err != nil {
		s.logger.Error(err.Error())
		return nil, err
	}

	base64Data := prod.Photo
	if !strings.Contains(base64Data, "base64,") {
		s.logger.Error("Uncorrect format", logger.String("correct", "base64"))
		return nil, fmt.Errorf("Uncorrect format")
	}

	randNameImg := GenerateNameImg()

	typeImg, err := getImageTypeFromData(prod.Photo)
	if err != nil {
		s.logger.Error(err.Error())
		return nil, err
	}

	parts := strings.Split(base64Data, "base64,")
	base64Data = parts[1]

	if err := os.MkdirAll("static", 0755); err != nil {
		s.logger.Error(err.Error())
		return nil, fmt.Errorf("failed to create static dir: %w", err)
	}

	path := fmt.Sprintf("static/%s.%s", randNameImg, typeImg)
	fileImg, err := os.Create(path)
	if err != nil {
		s.logger.Error(err.Error(), logger.String("path", path))
		return nil, fmt.Errorf("Error create file: %w", err)
	}
	defer fileImg.Close()

	writer := bufio.NewWriter(fileImg)
	decoder := base64.NewDecoder(base64.StdEncoding, strings.NewReader(base64Data))

	_, err = io.Copy(writer, decoder)
	if err != nil {
		s.logger.Error(err.Error())
		return nil, err
	}

	err = writer.Flush()
	if err != nil {
		s.logger.Error("failed to flush buffer", logger.ErrorField(err))
		return nil, fmt.Errorf("failed to flush buffer: %w", err)
	}

	prod.Photo = path

	product, err := s.repo.CreateFullProduct(ctx, prod)
	if err != nil {
		s.logger.Error(err.Error())
		return nil, err
	}

	return product, nil
}

func (s *Service) GetAllTypeProducts(ctx context.Context) ([]models.TypeProducts, error) {
	typeProducts, err := s.repo.SelectAllTypes(ctx)
	if err != nil {
		s.logger.Error(err.Error())
		return nil, err
	}

	return typeProducts, nil
}

func (s *Service) GetAllProductsOfType(ctx context.Context, typeProduct string) ([]models.ProductsDTO, error) {
	if len(typeProduct) == 0 {
		s.logger.Error("typeProduct cannot be empty")
		return nil, fmt.Errorf("typeProduct cannot be empty")
	}

	products, err := s.repo.SelectAllProductsOfType(ctx, typeProduct)
	if err != nil {
		s.logger.Error(err.Error())
		return nil, err
	}

	for i := range products {
		imgData, err := os.ReadFile(products[i].Photo)
		if err != nil {
			s.logger.Error(err.Error())
			return nil, fmt.Errorf("failed to read image %s: %w", products[i].Photo, err)
		}

		products[i].Photo = base64.StdEncoding.EncodeToString(imgData)
	}

	return products, nil
}

func (s *Service) GetAllProducts(ctx context.Context) ([]models.ProductsDTO, error) {
	products, err := s.repo.SelectAllProducts(ctx)
	if err != nil {
		s.logger.Error(err.Error())
		return nil, err
	}

	for i := range products {
		imgData, err := os.ReadFile(products[i].Photo)
		if err != nil {
			s.logger.Error(err.Error())
			return nil, fmt.Errorf("failed to read image %s: %w", products[i].Photo, err)
		}

		products[i].Photo = base64.StdEncoding.EncodeToString(imgData)
	}

	return products, nil
}
