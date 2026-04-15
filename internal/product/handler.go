package product

import "github.com/gin-gonic/gin"

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) GetProducts(c *gin.Context) {

	c.JSON(200, GetProducts())
}