package transport

import (
	"server/internal/service"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type HTTPServer struct {
	httpHandler *Handler
}

func NewServer(httpHandler *Handler) *HTTPServer {
	return &HTTPServer{
		httpHandler: httpHandler,
	}
}

func (serv *HTTPServer) StartServer() error {
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     service.GetLocalIPs(),
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.POST("/products", serv.httpHandler.CreateProduct)
	router.GET("/types", serv.httpHandler.GetTypeProducts)
	router.GET("products", serv.httpHandler.GetProducts)

	router.Run(":8080")

	return nil
}
