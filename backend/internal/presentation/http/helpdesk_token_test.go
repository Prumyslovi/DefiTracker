package http

import "testing"

func TestFormTokenEncryptionRoundTrip(t *testing.T) {
    secret := []byte("stable application secret used for tests")
    token := "employee-form-token-example"

    encrypted, err := encryptFormToken(secret, token)
    if err != nil {
        t.Fatalf("encrypt form token: %v", err)
    }
    if string(encrypted) == token {
        t.Fatal("form token must not be stored as plaintext")
    }

    decrypted, err := decryptFormToken(secret, encrypted)
    if err != nil {
        t.Fatalf("decrypt form token: %v", err)
    }
    if decrypted != token {
        t.Fatalf("decrypted token = %q, want %q", decrypted, token)
    }
}

func TestFormTokenEncryptionRejectsWrongSecretAndTampering(t *testing.T) {
    secret := []byte("stable application secret used for tests")
    encrypted, err := encryptFormToken(secret, "employee-form-token-example")
    if err != nil {
        t.Fatalf("encrypt form token: %v", err)
    }

    if _, err := decryptFormToken([]byte("different application secret"), encrypted); err == nil {
        t.Fatal("decrypting with another secret must fail")
    }

    encrypted[len(encrypted)-1] ^= 0x01
    if _, err := decryptFormToken(secret, encrypted); err == nil {
        t.Fatal("tampered ciphertext must be rejected")
    }
}
