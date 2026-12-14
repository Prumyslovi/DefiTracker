package security

import "testing"

func TestPasswordHashAndVerify(t *testing.T) {
    password := "CorrectPassword123!"

    hash, err := HashPassword(password)
    if err != nil {
        t.Fatalf("HashPassword returned error: %v", err)
    }

    if hash == password {
        t.Fatal("password must not be stored as plain text")
    }

    valid, err := VerifyPassword(password, hash)
    if err != nil {
        t.Fatalf("VerifyPassword returned error: %v", err)
    }

    if !valid {
        t.Fatal("correct password was rejected")
    }
}

func TestPasswordRejectsWrongPassword(t *testing.T) {
    hash, err := HashPassword("CorrectPassword123!")
    if err != nil {
        t.Fatalf("HashPassword returned error: %v", err)
    }

    valid, err := VerifyPassword("WrongPassword123!", hash)
    if err != nil {
        t.Fatalf("VerifyPassword returned error: %v", err)
    }

    if valid {
        t.Fatal("wrong password was accepted")
    }
}

func TestPasswordMinimumLength(t *testing.T) {
    _, err := HashPassword("short")
    if err == nil {
        t.Fatal("short password was accepted")
    }
}
