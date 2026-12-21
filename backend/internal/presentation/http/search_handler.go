package http

import (
	"errors"
	"net/http"
	"log"

	searchapp "defitracker/internal/application/search"

	"github.com/gin-gonic/gin"
)

type SearchHandler struct { service *searchapp.Service }

func NewSearchHandler(service *searchapp.Service) *SearchHandler {
	return &SearchHandler{service: service}
}

// Search возвращает совпадения только из доступных пользователю разделов.
func (h *SearchHandler) Search(c *gin.Context) {
	items, err := h.service.Search(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Query("q"))
	if err != nil {
		if errors.Is(err, searchapp.ErrInvalidQuery) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Введите от 2 до 100 символов для поиска."})
			return
		}
		log.Printf("Ошибка глобального поиска: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось выполнить поиск."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
