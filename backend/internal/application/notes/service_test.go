package notes

import (
 "context"
 "errors"
 "strings"
 "testing"
)

func TestSaveRejectsOversizedContent(t *testing.T) {
 service:=NewService(nil)
 _,err:=service.Save(context.Background(),"00000000-0000-0000-0000-000000000001","",Input{Title:"Test",Content:strings.Repeat("x",(20<<20)+1),Color:"yellow"})
 if !errors.Is(err,ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v",err) }
}

func TestGetRejectsInvalidID(t *testing.T) {
 service:=NewService(nil)
 _,err:=service.Get(context.Background(),"00000000-0000-0000-0000-000000000001","not-a-uuid")
 if !errors.Is(err,ErrInvalidInput) { t.Fatalf("expected ErrInvalidInput, got %v",err) }
}
