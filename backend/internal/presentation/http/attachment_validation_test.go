package http

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestReadAttachmentUploadReadsMultipartFile(t *testing.T) {
	previousMode := gin.Mode()
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(previousMode)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "отчёт.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("Обычный текст")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = request

	upload, status, message := readAttachmentUpload(context)
	if status != 0 {
		t.Fatalf("загрузка файла вернула статус %d: %s", status, message)
	}
	if upload == nil || upload.Name != "отчёт.txt" || string(upload.Data) != "Обычный текст" {
		t.Fatalf("multipart-файл прочитан неверно: %+v", upload)
	}
}

func TestReadAttachmentUploadRejectsMissingFile(t *testing.T) {
	previousMode := gin.Mode()
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(previousMode)

	request := httptest.NewRequest(http.MethodPost, "/upload", nil)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = request

	upload, status, _ := readAttachmentUpload(context)
	if upload != nil || status != http.StatusBadRequest {
		t.Fatalf("отсутствующий файл должен вернуть 400, получено upload=%+v status=%d", upload, status)
	}
}
