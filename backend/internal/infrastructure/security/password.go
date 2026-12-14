package security

import (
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
)

func HashPassword(password string) (string, error) {
    if len(password) < 12 {
        return "", fmt.Errorf("password must contain at least 12 bytes")
    }

    salt := make([]byte, saltLength)
    if _, err := rand.Read(salt); err != nil {
        return "", fmt.Errorf("generate password salt: %w", err)
    }

    hash := argon2.IDKey(
        []byte(password),
        salt,
        argonTime,
        argonMemory,
        argonThreads,
        argonKeyLen,
    )

    encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
    encodedHash := base64.RawStdEncoding.EncodeToString(hash)

    return fmt.Sprintf(
        "$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
        argonMemory,
        argonTime,
        argonThreads,
        encodedSalt,
        encodedHash,
    ), nil
}

func VerifyPassword(password, encodedHash string) (bool, error) {
    parts := strings.Split(encodedHash, "$")
    if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != "v=19" {
        return false, fmt.Errorf("invalid password hash format")
    }

    var memory, iterations uint32
    var threads uint8

    if _, err := fmt.Sscanf(
        parts[3],
        "m=%d,t=%d,p=%d",
        &memory,
        &iterations,
        &threads,
    ); err != nil {
        return false, fmt.Errorf("invalid Argon2 parameters: %w", err)
    }

    // Ограничиваем параметры, чтобы повреждённый хеш
    // не мог вызвать чрезмерное потребление ресурсов.
    if memory < 8*1024 || memory > 256*1024 ||
        iterations < 1 || iterations > 10 ||
        threads < 1 || threads > 8 {
        return false, fmt.Errorf("Argon2 parameters out of allowed range")
    }

    salt, err := base64.RawStdEncoding.DecodeString(parts[4])
    if err != nil || len(salt) < 8 || len(salt) > 64 {
        return false, fmt.Errorf("invalid password salt")
    }

    expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
    if err != nil || len(expectedHash) != 32 {
        return false, fmt.Errorf("invalid password hash")
    }

    actualHash := argon2.IDKey(
        []byte(password),
        salt,
        iterations,
        memory,
        threads,
        uint32(len(expectedHash)),
    )

    return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}
