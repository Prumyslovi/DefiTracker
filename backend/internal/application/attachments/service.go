package attachments

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"path"
	"strings"
	"time"
	"unicode"

	"defitracker/internal/domain"
)

type Kind string

const (
	TaskKind     Kind = "task"
	NoteKind     Kind = "note"
	HelpdeskKind Kind = "helpdesk"
	MaxFileSize       = 50 << 20
)

var (
	ErrInvalidInput     = errors.New("invalid attachment input")
	ErrUnsupportedType  = errors.New("unsupported attachment type")
	ErrTooLarge         = errors.New("attachment is too large")
	ErrNotFound         = errors.New("attachment not found")
)

type Metadata struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	MediaType string    `json:"media_type"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}

type File struct {
	Metadata
	Data []byte
}

type UploadInput struct {
	Name string
	Data []byte
}

type StoredFile struct {
	Name      string
	MediaType string
	SizeBytes int64
	SHA256    string
	Data      []byte
}

type Repository interface {
	List(ctx context.Context, kind Kind, parentID string) ([]Metadata, error)
	Save(ctx context.Context, kind Kind, parentID, actorID, submitterID string, file StoredFile) (Metadata, error)
	Get(ctx context.Context, kind Kind, parentID, attachmentID, actorID, submitterID string) (File, error)
	Delete(ctx context.Context, kind Kind, parentID, attachmentID, actorID, submitterID string) error
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) List(ctx context.Context, kind Kind, parentID string) ([]Metadata, error) {
	if !validKind(kind) || !domain.ValidUUID(parentID) {
		return nil, ErrInvalidInput
	}
	return s.repository.List(ctx, kind, parentID)
}

func (s *Service) Upload(ctx context.Context, kind Kind, parentID, actorID, submitterID string, input UploadInput) (Metadata, error) {
	if !validKind(kind) || !domain.ValidUUID(parentID) || len(input.Data) == 0 {
		return Metadata{}, ErrInvalidInput
	}
	if len(input.Data) > MaxFileSize {
		return Metadata{}, ErrTooLarge
	}
	if kind != HelpdeskKind && !domain.ValidUUID(actorID) {
		return Metadata{}, ErrInvalidInput
	}
	if kind == HelpdeskKind {
		if submitterID != "" && !domain.ValidUUID(submitterID) { return Metadata{}, ErrInvalidInput }
		if submitterID == "" && !domain.ValidUUID(actorID) { return Metadata{}, ErrInvalidInput }
	}

	name := normalizeName(input.Name)
	mediaType := strings.Split(http.DetectContentType(input.Data), ";")[0]
	if isUnsafeType(input.Name, mediaType) || isUnsafeType(name, mediaType) || isExecutableContent(input.Data) {
		return Metadata{}, ErrUnsupportedType
	}
	sum := sha256.Sum256(input.Data)
	return s.repository.Save(ctx, kind, parentID, actorID, submitterID, StoredFile{
		Name: name, MediaType: mediaType, SizeBytes: int64(len(input.Data)),
		SHA256: hex.EncodeToString(sum[:]), Data: input.Data,
	})
}

func (s *Service) Get(ctx context.Context, kind Kind, parentID, attachmentID, actorID, submitterID string) (File, error) {
	if !validKind(kind) || !domain.ValidUUID(parentID) || !domain.ValidUUID(attachmentID) {
		return File{}, ErrInvalidInput
	}
	if kind == NoteKind && !domain.ValidUUID(actorID) {
		return File{}, ErrInvalidInput
	}
	if kind == HelpdeskKind && submitterID != "" && !domain.ValidUUID(submitterID) {
		return File{}, ErrInvalidInput
	}
	return s.repository.Get(ctx, kind, parentID, attachmentID, actorID, submitterID)
}

func (s *Service) Delete(ctx context.Context, kind Kind, parentID, attachmentID, actorID, submitterID string) error {
	if !validKind(kind) || !domain.ValidUUID(parentID) || !domain.ValidUUID(attachmentID) {
		return ErrInvalidInput
	}
	if kind == NoteKind && !domain.ValidUUID(actorID) {
		return ErrInvalidInput
	}
	if kind == HelpdeskKind && submitterID != "" && !domain.ValidUUID(submitterID) {
		return ErrInvalidInput
	}
	return s.repository.Delete(ctx, kind, parentID, attachmentID, actorID, submitterID)
}

func validKind(kind Kind) bool {
	return kind == TaskKind || kind == NoteKind || kind == HelpdeskKind
}

// Нормализует имя файла, сохраняя расширение при ограничении длины.
func normalizeName(name string) string {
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

// Запрещает исполняемые файлы, сценарии, разметку и форматы с активным содержимым.
func isUnsafeType(name, mediaType string) bool {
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
	switch strings.ToLower(strings.TrimSpace(strings.Split(mediaType, ";")[0])) {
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

func isExecutableContent(data []byte) bool {
	if len(data) >= 2 && bytes.Equal(data[:2], []byte("MZ")) {
		return true
	}
	if len(data) >= 4 {
		signature := data[:4]
		for _, magic := range [][]byte{
			{0x7f, 'E', 'L', 'F'},
			{0xfe, 0xed, 0xfa, 0xce},
			{0xfe, 0xed, 0xfa, 0xcf},
			{0xce, 0xfa, 0xed, 0xfe},
			{0xcf, 0xfa, 0xed, 0xfe},
			{0xca, 0xfe, 0xba, 0xbe},
			{0x00, 'a', 's', 'm'},
			{'d', 'e', 'x', '\n'},
		} {
			if bytes.Equal(signature, magic) {
				return true
			}
		}
	}
	sample := bytes.ToLower(bytes.TrimSpace(data[:min(len(data), 512)]))
	for _, prefix := range [][]byte{
		[]byte("#!"), []byte("<?php"), []byte("<script"), []byte("<html"),
		[]byte("<!doctype html"), []byte("<svg"),
	} {
		if bytes.HasPrefix(sample, prefix) {
			return true
		}
	}
	return false
}
