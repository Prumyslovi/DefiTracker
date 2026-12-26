package http

import "testing"

func TestUnsafeAttachmentTypesAreRejected(t *testing.T) {
	for _, item := range []struct{name, media string}{
		{"script.js", "text/plain"},
		{"query.sql", "application/octet-stream"},
		{"data.json", "application/json"},
		{"page.html", "text/html"},
		{"image.svg", "image/svg+xml"},
		{"installer.exe", "application/octet-stream"},
		{"report.pdf", "application/pdf"},
		{"table.csv", "text/csv"},
		{"photo.png", "image/png"},
	} {
		got := isUnsafeAttachment(item.name, item.media)
		want := item.name == "script.js" || item.name == "query.sql" || item.name == "data.json" ||
			item.name == "page.html" || item.name == "image.svg" || item.name == "installer.exe"
		if got != want {
			t.Errorf("isUnsafeAttachment(%q, %q) = %v, want %v", item.name, item.media, got, want)
		}
	}
}
