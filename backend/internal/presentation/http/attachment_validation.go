package http

import (
	"mime"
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
		name = string(runes[:255])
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
	value, err := mime.FormatMediaType(disposition, map[string]string{"filename": normalizeAttachmentName(name)})
	if err != nil {
		value = disposition
	}
	c.Header("Content-Disposition", value)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
}
