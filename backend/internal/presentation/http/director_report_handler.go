package http

import (
	"errors"
	"log"
	"net/http"

	reportsapp "defitracker/internal/application/reports"

	"github.com/gin-gonic/gin"
)

type DirectorReportHandler struct {
	service *reportsapp.Service
}

func NewDirectorReportHandler(service *reportsapp.Service) *DirectorReportHandler {
	return &DirectorReportHandler{service: service}
}

func (h *DirectorReportHandler) Get(c *gin.Context) {
	month := c.Param("month")
	result, err := h.service.Get(c.Request.Context(), month)
	if err != nil {
		directorReportError(c, err, "get", month)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *DirectorReportHandler) Tasks(c *gin.Context) {
	month := c.Param("month")
	result, err := h.service.MonthlyTasks(c.Request.Context(), month)
	if err != nil {
		directorReportError(c, err, "tasks", month)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": result})
}

func (h *DirectorReportHandler) Save(c *gin.Context) {
	var input struct {
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте месяц и текст отчёта."})
		return
	}
	result, err := h.service.Save(c.Request.Context(), c.Param("month"), input.Content, c.GetString("user_id"))
	if err != nil {
		directorReportError(c, err, "save", c.Param("month"))
		return
	}
	c.JSON(http.StatusOK, result)
}

func directorReportError(c *gin.Context, err error, operation, month string) {
	switch {
	case errors.Is(err, reportsapp.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте месяц и текст отчёта."})
	case errors.Is(err, reportsapp.ErrContentTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Отчёт превышает допустимый размер 100 000 символов."})
	default:
		log.Printf("Ошибка месячного отчёта команды: request_id=%s operation=%s month=%q error=%+v", c.GetString(requestIDKey), operation, month, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось выполнить операцию с месячным отчётом команды.", "request_id": c.GetString(requestIDKey)})
	}
}
