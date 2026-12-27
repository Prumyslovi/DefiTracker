package http

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"path"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
)

const maxAttachmentSize = 50 << 20

// Проверяет расширение и фактический тип файла, чтобы не сохранять исполняемый код и сценарии.
func isUnsafeAttachment(name, mediaType string) bool {
	switch strings.ToLower(path.Ext(name)) {
	case ".exe", ".dll", ".com", ".bat", ".cmd", ".ps1", ".psm1", ".psd1", ".ps1xml",
		".sh", ".bash", ".js", ".mjs", ".cjs", ".vbs", ".vbe", ".wsf", ".hta", ".scr",
		".msi", ".msp", ".jar", ".class", ".py", ".pyc", ".rb", ".pl", ".php", ".phtml",
		".cgi", ".asp", ".aspx", ".jsp", ".jspx", ".sql", ".json", ".html", ".htm",
		".xml", ".xhtml", ".svg", ".xsl", ".xslt", ".mht", ".mhtml", ".wasm",
		".lnk", ".url", ".webloc", ".desktop", ".scf", ".reg", ".inf", ".cpl", ".ocx",
		".sys", ".drv", ".vxd", ".gadget", ".chm", ".application", ".appref-ms",
		".apk", ".aab", ".dex", ".so", ".dylib", ".app", ".deb", ".rpm", ".pkg",
		".dmg", ".iso", ".img", ".vhd", ".vhdx", ".vmdk", ".ova", ".ovf",
		".docm", ".xlsm", ".pptm", ".dotm", ".xltm", ".potm", ".ppam", ".xlam", ".sldm", ".xlsb":
		return true
	}

	mediaType = strings.ToLower(strings.TrimSpace(strings.Split(mediaType, ";")[0]))
	switch mediaType {
	case "application/javascript", "text/javascript", "application/json",
		"application/xml", "text/xml", "text/html", "application/xhtml+xml", "image/svg+xml",
		"application/x-sh", "text/x-shellscript", "application/x-msdownload",
		"application/x-dosexec", "application/x-msdos-program", "application/x-msi",
		"application/x-ms-shortcut", "application/x-executable", "application/x-sharedlib",
		"application/x-elf", "application/wasm", "application/x-httpd-php",
		"application/x-perl", "application/x-python-code", "application/x-ruby",
		"application/java-archive", "application/vnd.android.package-archive",
		"application/x-iso9660-image":
		return true
	}
	return false
}

// Нормализует имя файла до безопасного имени, допустимого в базе и HTTP-заголовках.
func normalizeAttachmentName(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return "вложение"
	}
	runes := []rune(name)
	if len(runes) > 255 {
		extension := []rune(path.Ext(name))
		if len(extension) < 255 {
			name = string(runes[:255-len(extension)]) + string(extension)
		} else {
			name = string(runes[:255])
		}
	}
	return name
}

func isPreviewableAttachment(mediaType string) bool {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mediaType, ";")[0])) {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp",
		"application/pdf", "text/plain", "text/csv":
		return true
	default:
		return false
	}
}

// Запрещает браузеру самостоятельно определять тип содержимого и открывает встроенный просмотр только для безопасных форматов.
func setAttachmentResponseHeaders(c *gin.Context, name, mediaType string, allowInline bool) {
	disposition := "attachment"
	if allowInline && isPreviewableAttachment(mediaType) {
		disposition = "inline"
	}
	value := mime.FormatMediaType(disposition, map[string]string{"filename": normalizeAttachmentName(name)})
	if value == "" {
		value = disposition
	}
	c.Header("Content-Disposition", value)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
}

type attachmentUpload struct {
	Name      string
	MediaType string
	Size      int64
	SHA256    string
	Data      []byte
}

// Считывает файл один раз, проверяет фактический размер и тип, а также готовит контрольную сумму.
func readAttachmentUpload(c *gin.Context) (*attachmentUpload, int, string) {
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

	if header.Size < 1 || header.Size > maxAttachmentSize {
		return nil, http.StatusRequestEntityTooLarge, "Размер файла должен быть от 1 байта до 50 МБ."
	}
	data, err := io.ReadAll(io.LimitReader(file, maxAttachmentSize+1))
	if err != nil || len(data) == 0 {
		return nil, http.StatusBadRequest, "Не удалось прочитать файл."
	}
	if len(data) > maxAttachmentSize {
		return nil, http.StatusRequestEntityTooLarge, "Размер файла превышает 50 МБ."
	}

	mediaType := strings.Split(http.DetectContentType(data), ";")[0]
	name := normalizeAttachmentName(header.Filename)
	if isUnsafeAttachment(header.Filename, mediaType) || isUnsafeAttachment(name, mediaType) {
		return nil, http.StatusUnsupportedMediaType, "Этот тип файла нельзя прикрепить."
	}
	sum := sha256.Sum256(data)
	return &attachmentUpload{
		Name: name, MediaType: mediaType, Size: int64(len(data)),
		SHA256: hex.EncodeToString(sum[:]), Data: data,
	}, 0, ""
}
