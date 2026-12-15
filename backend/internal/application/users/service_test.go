package users

import (
	"context"
	"testing"
)

func TestEmailValidation(t *testing.T) {
	if !validEmail(normalizeEmail(" USER@example.com ")) { t.Fatal("valid email was rejected") }
	if validEmail("not-an-email") { t.Fatal("invalid email was accepted") }
	if validEmail("Name <user@example.com>") { t.Fatal("display name must not be accepted") }
}

func TestCreateValidatesBeforeHashing(t *testing.T) {
	called:=false
	s:=NewService(nil,func(ctx context.Context,p string)(string,error){called=true;return "hash",nil},
		func(context.Context,string,string)(bool,error){return false,nil})
	_,err:=s.Create(context.Background(),CreateInput{Email:"wrong",Password:"short",FirstName:"A",LastName:"B"})
	if err==nil||called {t.Fatal("invalid account reached password hashing")}
}
