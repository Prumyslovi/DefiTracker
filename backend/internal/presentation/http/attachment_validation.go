package http

import (
	"path/filepath"
	"strings"
)

// Проверяет расширение и фактический тип файла, чтобы не сохранять исполняемый код и сценарии.
func isUnsafeAttachment(name, mediaType string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".exe", ".dll", ".com", ".bat", ".cmd", ".ps1", ".sh", ".bash",
		".js", ".mjs", ".cjs", ".vbs", ".vbe", ".wsf", ".hta", ".scr", ".msi", ".jar",
		".py", ".rb", ".pl", ".php", ".sql", ".json", ".html", ".htm", ".xml", ".svg":
		return true
	}
	mediaType = strings.ToLower(strings.TrimSpace(strings.Split(mediaType, ";")[0]))
	switch mediaType {
	case "application/javascript", "text/javascript", "application/json",
		"application/xml", "text/xml", "text/html", "image/svg+xml",
		"application/x-sh", "application/x-msdownload", "application/x-dosexec":
		return true
	}
	return false
}
