package order

import (
	"github.com/gin-gonic/gin"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) CreateOrder(c *gin.Context) {

	var o Order
	c.BindJSON(&o)

	result := Create(o)

	c.JSON(200, result)
}