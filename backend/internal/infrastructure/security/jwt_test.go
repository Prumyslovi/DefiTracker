package security

import (
"strings"
"testing"
"time"
)

func TestAccessTokenGenerateAndValidate(t *testing.T) {
manager, err := NewTokenManager(
"0123456789abcdef0123456789abcdef",
10*time.Minute,
)
if err != nil {
t.Fatal(err)
}

token, err := manager.GenerateAccessToken(
"123e4567-e89b-12d3-a456-426614174000",
"admin",
)
if err != nil {
t.Fatal(err)
}

claims, err := manager.ValidateAccessToken(token)
if err != nil {
t.Fatal(err)
}

if claims.Subject != "123e4567-e89b-12d3-a456-426614174000" {
t.Errorf("unexpected subject: %s", claims.Subject)
}

if claims.Role != "admin" {
t.Errorf("unexpected role: %s", claims.Role)
}
}

func TestAccessTokenRejectsTamperedToken(t *testing.T) {
manager, err := NewTokenManager(
"0123456789abcdef0123456789abcdef",
10*time.Minute,
)
if err != nil {
t.Fatal(err)
}

token, err := manager.GenerateAccessToken(
"123e4567-e89b-12d3-a456-426614174000",
"user",
)
if err != nil {
t.Fatal(err)
}

tamperedToken := token[:len(token)-1] + "x"

_, err = manager.ValidateAccessToken(tamperedToken)
if err == nil {
t.Fatal("expected tampered token to be rejected")
}
}

func TestAccessTokenRejectsInvalidRole(t *testing.T) {
manager, err := NewTokenManager(
"0123456789abcdef0123456789abcdef",
10*time.Minute,
)
if err != nil {
t.Fatal(err)
}

_, err = manager.GenerateAccessToken(
"123e4567-e89b-12d3-a456-426614174000",
"superuser",
)
if err == nil {
t.Fatal("expected invalid role to be rejected")
}
}

func TestAccessTokenRejectsShortSecret(t *testing.T) {
_, err := NewTokenManager("short", 10*time.Minute)
if err == nil {
t.Fatal("expected short secret to be rejected")
}
}

func TestAccessTokenRejectsEmptyUserID(t *testing.T) {
manager, err := NewTokenManager(
"0123456789abcdef0123456789abcdef",
10*time.Minute,
)
if err != nil {
t.Fatal(err)
}

_, err = manager.GenerateAccessToken("", "user")
if err == nil {
t.Fatal("expected empty user ID to be rejected")
}
}

func TestAccessTokenHasThreeParts(t *testing.T) {
manager, err := NewTokenManager(
"0123456789abcdef0123456789abcdef",
10*time.Minute,
)
if err != nil {
t.Fatal(err)
}

token, err := manager.GenerateAccessToken("user-id", "user")
if err != nil {
t.Fatal(err)
}

if len(strings.Split(token, ".")) != 3 {
t.Fatal("JWT must contain three parts")
}
}
