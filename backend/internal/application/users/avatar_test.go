package users

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func TestNormalizeAvatar(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 500, 250))); err != nil {
		t.Fatal(err)
	}
	input := "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	encoded, err := normalizeAvatar(input)
	if err != nil || !strings.HasPrefix(encoded, "data:image/jpeg;base64,") {
		t.Fatalf("аватар не обработан: %v", err)
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, "data:image/jpeg;base64,"))
	if err != nil {
		t.Fatal(err)
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width != 192 || config.Height != 192 {
		t.Fatalf("неверный размер: %+v, %v", config, err)
	}
	for _, value := range []string{"data:image/svg+xml;base64,AAAA", "data:image/png;base64,AAAA", "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())} {
		if _, err := normalizeAvatar(value); err != ErrInvalidInput {
			t.Fatalf("недопустимый формат принят: %v", err)
		}
	}
}
