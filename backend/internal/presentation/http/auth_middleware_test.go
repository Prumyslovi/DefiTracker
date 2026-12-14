package http

import (
"net/http"
"net/http/httptest"
"testing"
"time"

"github.com/gin-gonic/gin"

"defitracker/internal/infrastructure/security"
)

func TestAuthMiddleware(t *testing.T) {
gin.SetMode(gin.TestMode)

manager, err := security.NewTokenManager(
"0123456789abcdef0123456789abcdef",
10*time.Minute,
)
if err != nil {
t.Fatal(err)
}

tests := []struct {
name           string
token          string
expectedStatus int
}{
{
name:           "missing token",
token:          "",
expectedStatus: http.StatusUnauthorized,
},
{
name:           "invalid token",
token:          "invalid.token.value",
expectedStatus: http.StatusUnauthorized,
},
{
name:           "valid token",
token:          "",
expectedStatus: http.StatusOK,
},
}

validToken, err := manager.GenerateAccessToken(
"123e4567-e89b-12d3-a456-426614174000",
"admin",
)
if err != nil {
t.Fatal(err)
}

tests[2].token = validToken

for _, test := range tests {
t.Run(test.name, func(t *testing.T) {
router := gin.New()

router.GET(
"/protected",
AuthMiddleware(manager),
func(c *gin.Context) {
c.JSON(http.StatusOK, gin.H{
"id":   c.GetString("user_id"),
"role": c.GetString("user_role"),
})
},
)

request := httptest.NewRequest(
http.MethodGet,
"/protected",
nil,
)

if test.token != "" {
request.Header.Set(
"Authorization",
"Bearer "+test.token,
)
}

response := httptest.NewRecorder()
router.ServeHTTP(response, request)

if response.Code != test.expectedStatus {
t.Errorf(
"expected status %d, got %d",
test.expectedStatus,
response.Code,
)
}
})
}
}
