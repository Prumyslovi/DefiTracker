package http

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestUnsafeAttachmentTypesAreRejected(t *testing.T) {
	for _, item := range []struct {
		name, media string
		want        bool
	}{
		{"script.js", "text/plain", true},
		{"query.sql", "application/octet-stream", true},
		{"data.json", "application/json", true},
		{"page.html", "text/html", true},
		{"image.svg", "image/svg+xml", true},
		{"installer.exe", "application/octet-stream", true},
		{"shortcut.lnk", "application/octet-stream", true},
		{"script.psm1", "text/plain", true},
		{"macro.xlsm", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", true},
		{"package.apk", "application/octet-stream", true},
		{"payload.bin", "application/x-executable", true},
		{"report.pdf", "application/pdf", false},
		{"table.csv", "text/csv", false},
		{"photo.png", "image/png", false},
	} {
		if got := isUnsafeAttachment(item.name, item.media); got != item.want {
			t.Errorf("isUnsafeAttachment(%q, %q) = %v, want %v", item.name, item.media, got, item.want)
		}
	}
}

func TestNormalizeAttachmentName(t *testing.T) {
	tests := []struct{ input, want string }{
		{"C:\\Users\\Public\\отчёт.pdf", "отчёт.pdf"},
		{"../../скриншот.png", "скриншот.png"},
		{"  \r\n ", "вложение"},
		{"../", "вложение"},
	}
	for _, test := range tests {
		if got := normalizeAttachmentName(test.input); got != test.want {
			t.Errorf("normalizeAttachmentName(%q) = %q, want %q", test.input, got, test.want)
		}
	}
	longName := strings.Repeat("я", 260) + ".pdf"
	normalized := normalizeAttachmentName(longName)
	if len([]rune(normalized)) != 255 {
		t.Errorf("длина нормализованного имени = %d, ожидалось 255 символов", len([]rune(normalized)))
	}
	if !strings.HasSuffix(normalized, ".pdf") {
		t.Errorf("расширение файла потеряно при нормализации: %q", normalized)
	}
	dangerousLongName := strings.Repeat("a", 260) + ".exe"
	if !isUnsafeAttachment(dangerousLongName, "application/octet-stream") {
		t.Fatal("опасное расширение в длинном имени должно блокироваться")
	}
}

func TestReadAttachmentUploadValidatesFileBeforeStorage(t *testing.T) {
	previousMode := gin.Mode()
	gin.SetMode(gin.TestMode)
	defer gin.SetMode(previousMode)
	for _, test := range []struct {
		name       string
		data       string
		wantStatus int
	}{
		{name: "report.txt", data: "Обычный текст", wantStatus: 0},
		{name: "script.js", data: "console.log('опасный сценарий')", wantStatus: 415},
		{name: "query.sql", data: "SELECT 1;", wantStatus: 415},
	} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		part, err := writer.CreateFormFile("file", test.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write([]byte(test.data)); err != nil {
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

		upload, status, _ := readAttachmentUpload(context)
		if status != test.wantStatus {
			t.Fatalf("файл %q: статус %d, ожидался %d", test.name, status, test.wantStatus)
		}
		if test.wantStatus == 0 {
			if upload == nil || upload.Name != test.name || string(upload.Data) != test.data || len(upload.SHA256) != 64 {
				t.Fatalf("безопасный файл обработан неверно: %+v", upload)
			}
		} else if upload != nil {
			t.Fatalf("опасный файл %q не должен передаваться на сохранение", test.name)
		}
	}
}
