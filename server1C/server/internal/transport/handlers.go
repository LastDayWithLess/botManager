package transport

import (
	"context"
	"fmt"
	"net/http"
	"server/internal/models"
	"server/internal/service"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	serv *service.Service
}

func NewHandler(serv *service.Service) *Handler {
	return &Handler{serv: serv}
}

func (h *Handler) CreateProduct(c *gin.Context) {
	contentType := c.Request.Header.Get("Content-Type")

	if strings.Compare(contentType, "application/json") != 0 {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{
			"error":    "Unsupported Media Type",
			"message":  "Content-Type must be application/json",
			"received": contentType,
			"expected": "application/json",
		})
		return
	}

	var product models.ProductsDTO

	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})

		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := h.serv.CreateProduct(ctx, &product)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})

		return
	}

	c.JSON(http.StatusCreated, result)
}

func (h *Handler) GetTypeProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	types, err := h.serv.GetAllTypeProducts(ctx)
	if len(types) == 0 {
		c.JSON(http.StatusOK, []any{})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, types)
}

func (h *Handler) GetProducts(c *gin.Context) {
	queryParams := c.Request.URL.Query()

	if len(queryParams) > 0 {
		for key := range queryParams {
			if key != "type" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error":           "invalid query parameter",
					"message":         fmt.Sprintf("unknown parameter: '%s'. Only 'type' is allowed", key),
					"example":         "/products?type=electronics or /products",
					"received_params": queryParams,
				})
				return
			}
		}
	}

	typeProducts := c.Query("type")

	if _, exists := c.GetQuery("type"); exists && typeProducts == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "type parameter cannot be empty",
			"message": "if provided, type must have a value",
			"example": "/products?type=electronics or /products",
		})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var products []models.ProductsDTO
	var err error

	if typeProducts == "" {
		products, err = h.serv.GetAllProducts(ctx)
	} else {
		products, err = h.serv.GetAllProductsOfType(ctx, typeProducts)
	}

	if len(products) == 0 {
		c.JSON(http.StatusOK, []any{})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, products)
}
