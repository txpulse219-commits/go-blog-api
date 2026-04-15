package auth

import (
	"net/http"

	"github.com/txpulse219-commits/go-blog-api/pkg/jwt"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	Service *Service
	Secret  string
}

func NewHandler(secret string) *Handler {

	return &Handler{
		Service: &Service{Repo: &Repository{}},
		Secret:  secret,
	}
}

func (h *Handler) Login(c *gin.Context) {

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	c.BindJSON(&req)

	user, ok := h.Service.Login(req.Email, req.Password)

	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid"})
		return
	}

	token := jwt.Generate(user.ID, h.Secret)

	c.JSON(200, gin.H{"token": token})
}
