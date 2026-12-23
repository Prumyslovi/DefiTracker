package http

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNewRouterRegistersAllRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("router registration panicked: %v", recovered)
		}
	}()
	router := NewRouter(nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	if router == nil { t.Fatal("router is nil") }
}
