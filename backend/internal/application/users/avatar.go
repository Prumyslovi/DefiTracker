package users

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	_ "image/png"
	"strings"
)

// Принимаем JPEG/PNG, проверяем содержимое и сохраняем компактное безопасное изображение.
func normalizeAvatar(raw string) (string, error) {
	if len(raw) > 7*1024*1024 {
		return "", ErrInvalidInput
	}
	prefix, encoded, ok := strings.Cut(raw, ",")
	if !ok || (prefix != "data:image/jpeg;base64" && prefix != "data:image/png;base64") {
		return "", ErrInvalidInput
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) > 5*1024*1024 {
		return "", ErrInvalidInput
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 || (format != "jpeg" && format != "png") {
		return "", ErrInvalidInput
	}
	if (format == "jpeg" && prefix != "data:image/jpeg;base64") || (format == "png" && prefix != "data:image/png;base64") {
		return "", ErrInvalidInput
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", ErrInvalidInput
	}
	bounds := src.Bounds()
	side := bounds.Dx()
	if bounds.Dy() < side {
		side = bounds.Dy()
	}
	size := side
	if size > 192 {
		size = 192
	}
	x0, y0 := bounds.Min.X+(bounds.Dx()-side)/2, bounds.Min.Y+(bounds.Dy()-side)/2
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dst.Set(x, y, src.At(x0+x*side/size, y0+y*side/size))
		}
	}
	var output bytes.Buffer
	if err = jpeg.Encode(&output, dst, &jpeg.Options{Quality: 82}); err != nil {
		return "", ErrInvalidInput
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(output.Bytes()), nil
}
