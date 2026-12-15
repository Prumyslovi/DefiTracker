package security

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonTime    uint32 = 3
	argonMemory  uint32 = 64 * 1024
	argonThreads uint8  = 2
	argonKeyLen  uint32 = 32
	saltLength          = 16
	maxConcurrentPasswordOperations = 10
)

var passwordSlots = make(chan struct{}, maxConcurrentPasswordOperations)

func argon2IDKey(password, salt []byte, time, memory uint32, threads uint8, keyLen uint32) []byte {
	return argon2.IDKey(password, salt, time, memory, threads, keyLen)
}

func acquirePasswordSlot(ctx context.Context) error {
	select {
	case passwordSlots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func releasePasswordSlot() {
	<-passwordSlots
}

func HashPassword(password string) (string, error) {
	return HashPasswordContext(context.Background(), password)
}

func HashPasswordContext(ctx context.Context, password string) (string, error) {
	if len(password) < 12 {
		return "", fmt.Errorf("password must contain at least 12 bytes")
	}
	if err := acquirePasswordSlot(ctx); err != nil {
		return "", err
	}
	defer releasePasswordSlot()

	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	hash := argon2IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

func VerifyPassword(password, encodedHash string) (bool, error) {
	return VerifyPasswordContext(context.Background(), password, encodedHash)
}

func VerifyPasswordContext(ctx context.Context, password, encodedHash string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false, fmt.Errorf("invalid password hash format")
	}

	var memory, iterations uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil {
		return false, fmt.Errorf("invalid Argon2 parameters: %w", err)
	}
	// Верхняя граница памяти соответствует текущему формату хешей и ограничивает стоимость проверки.
	if memory < 8*1024 || memory > argonMemory || iterations < 1 || iterations > 4 || threads < 1 || threads > 4 {
		return false, fmt.Errorf("Argon2 parameters out of allowed range")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 || len(salt) > 64 {
		return false, fmt.Errorf("invalid password salt")
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expectedHash) != int(argonKeyLen) {
		return false, fmt.Errorf("invalid password hash")
	}

	if err := acquirePasswordSlot(ctx); err != nil {
		return false, err
	}
	defer releasePasswordSlot()

	actualHash := argon2IDKey([]byte(password), salt, iterations, memory, threads, uint32(len(expectedHash)))
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
