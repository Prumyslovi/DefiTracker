package http

import (
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"strings"

	attachmentsapp "defitracker/internal/application/attachments"

	"github.com/gin-gonic/gin"
)

// Считывает multipart-файл. Проверка содержимого и подготовка метаданных выполняются прикладным сервисом.
func readAttachmentUpload(c *gin.Context) (*attachmentsapp.UploadInput, int, string) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 52<<20)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			return nil, http.StatusRequestEntityTooLarge, "Размер запроса превышает допустимый предел."
		}
		return nil, http.StatusBadRequest, "Добавьте файл для загрузки."
	}
	defer file.Close()

	if header.Size < 1 {
		return nil, http.StatusBadRequest, "Пустой файл нельзя прикрепить."
	}
	if header.Size > attachmentsapp.MaxFileSize {
		return nil, http.StatusRequestEntityTooLarge, "Размер файла не должен превышать 50 МБ."
	}
	data, err := io.ReadAll(io.LimitReader(file, attachmentsapp.MaxFileSize+1))
	if err != nil || len(data) == 0 {
		return nil, http.StatusBadRequest, "Не удалось прочитать файл."
	}
	if len(data) > attachmentsapp.MaxFileSize {
		return nil, http.StatusRequestEntityTooLarge, "Размер файла не должен превышать 50 МБ."
	}
	return &attachmentsapp.UploadInput{Name: header.Filename, Data: data}, 0, ""
}

func attachmentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, attachmentsapp.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректные данные вложения."})
	case errors.Is(err, attachmentsapp.ErrTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Размер файла не должен превышать 50 МБ."})
	case errors.Is(err, attachmentsapp.ErrUnsupportedType):
		c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Этот тип файла нельзя прикрепить."})
	case errors.Is(err, attachmentsapp.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Вложение или связанная запись не найдены."})
	default:
		log.Printf("Ошибка операции с вложением: request_id=%s method=%s path=%s error=%v", c.GetString(requestIDKey), c.Request.Method, redactSensitivePath(c.Request.URL.Path), err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось выполнить операцию с вложением."})
	}
}

func setAttachmentResponseHeaders(c *gin.Context, name, mediaType string, allowInline bool) {
	disposition := "attachment"
	if allowInline && isPreviewableMediaType(mediaType) {
		disposition = "inline"
	}
	value := mime.FormatMediaType(disposition, map[string]string{"filename": name})
	if value == "" {
		value = disposition
	}
	c.Header("Content-Disposition", value)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
}

func isPreviewableMediaType(mediaType string) bool {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mediaType, ";")[0])) {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp",
		"application/pdf", "text/plain", "text/csv":
		return true
	default:
		return false
	}
}
