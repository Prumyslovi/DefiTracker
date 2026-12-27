package attachments

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeRepository struct {
	saved StoredFile
}

func (r *fakeRepository) List(context.Context, Kind, string) ([]Metadata, error) {
	return []Metadata{}, nil
}
func (r *fakeRepository) Save(_ context.Context, _ Kind, _ string, _ string, _ string, file StoredFile) (Metadata, error) {
	r.saved = file
	return Metadata{Name: file.Name, MediaType: file.MediaType, SizeBytes: file.SizeBytes}, nil
}
func (r *fakeRepository) Get(context.Context, Kind, string, string, string, string) (File, error) {
	return File{}, nil
}
func (r *fakeRepository) Delete(context.Context, Kind, string, string, string, string) error {
	return nil
}

func TestUploadRejectsExecutableAndScriptFiles(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)
	actor := "123e4567-e89b-12d3-a456-426614174000"
	for _, name := range []string{"script.js", "query.sql", "installer.exe", "shortcut.lnk", "macro.xlsm"} {
		_, err := service.Upload(context.Background(), TaskKind, actor, actor, "", UploadInput{Name: name, Data: []byte("обычный текст")})
		if !errors.Is(err, ErrUnsupportedType) {
			t.Errorf("файл %q должен быть запрещён, получено: %v", name, err)
		}
	}
}

func TestUploadNormalizesNameAndStoresDetectedTypeAndHash(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)
	actor := "123e4567-e89b-12d3-a456-426614174000"
	result, err := service.Upload(context.Background(), NoteKind, actor, actor, "", UploadInput{
		Name: "C:\\Users\\Public\\отчёт.txt", Data: []byte("Обычный текст"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Name != "отчёт.txt" || repository.saved.MediaType != "text/plain" || len(repository.saved.SHA256) != 64 {
		t.Fatalf("файл обработан неверно: result=%+v saved=%+v", result, repository.saved)
	}
}

func TestUploadRejectsOversizedAndInvalidRequests(t *testing.T) {
	service := NewService(&fakeRepository{})
	actor := "123e4567-e89b-12d3-a456-426614174000"
	if _, err := service.Upload(context.Background(), TaskKind, actor, actor, "", UploadInput{Name: "large.pdf", Data: make([]byte, MaxFileSize+1)}); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("слишком большой файл должен быть отклонён, получено: %v", err)
	}
	if _, err := service.Upload(context.Background(), TaskKind, "invalid", actor, "", UploadInput{Name: "x.txt", Data: []byte("x")}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("неверный идентификатор должен быть отклонён, получено: %v", err)
	}
	if _, err := service.Upload(context.Background(), TaskKind, actor, actor, "", UploadInput{Name: "empty.txt"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("пустой файл должен быть отклонён, получено: %v", err)
	}
	if got := normalizeName(strings.Repeat("я", 260) + ".pdf"); len([]rune(got)) != 255 || !strings.HasSuffix(got, ".pdf") {
		t.Fatalf("имя файла нормализовано неверно: %q", got)
	}
}


func TestUploadRejectsExecutableContentRegardlessOfExtension(t *testing.T) {
	repository := &fakeRepository{}
	service := NewService(repository)
	actor := "123e4567-e89b-12d3-a456-426614174000"
	payloads := [][]byte{
		append([]byte{0x7f, 'E', 'L', 'F'}, make([]byte, 32)...),
		append([]byte("MZ"), make([]byte, 64)...),
		[]byte("#!/bin/sh\necho unsafe"),
		[]byte("<?php echo 'unsafe';"),
	}
	for _, data := range payloads {
		_, err := service.Upload(context.Background(), TaskKind, actor, actor, "", UploadInput{Name: "renamed.txt", Data: data})
		if !errors.Is(err, ErrUnsupportedType) {
			t.Fatalf("исполняемое содержимое должно блокироваться независимо от расширения, получено: %v", err)
		}
	}
}
