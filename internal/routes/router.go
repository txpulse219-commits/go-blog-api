package routes

import (
	"github.com/txpulse219-commits/go-blog-api/internal/auth"
	"github.com/txpulse219-commits/go-blog-api/internal/middleware"
	"github.com/txpulse219-commits/go-blog-api/internal/order"
	"github.com/txpulse219-commits/go-blog-api/internal/product"

	"github.com/gin-gonic/gin"
)

func Setup(secret string) *gin.Engine {

	r := gin.Default()

	authH := auth.NewHandler(secret)
	productH := product.NewHandler()
	orderH := order.NewHandler()

	api := r.Group("/api")

	api.POST("/login", authH.Login)

	api.GET("/products", productH.GetProducts)

	orderGroup := api.Group("/orders")
	orderGroup.Use(middleware.Auth())
	orderGroup.POST("/", orderH.CreateOrder)

	return r
}
