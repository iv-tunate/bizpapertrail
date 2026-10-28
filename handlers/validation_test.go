package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo"
)

func TestTeamCreateValidation(t *testing.T) {
	tests := []struct {
		name string
		json string
	}{
		{"valid", `{"name":"John Doe","email":"john@example.com","password":"Password123#","business_ids":["` + uuid.New().String() + `"]}`},
		{"empty business_ids", `{"name":"John Doe","email":"john@example.com","password":"Password123#","business_ids":[]}`},
		{"null business_ids", `{"name":"John Doe","email":"john@example.com","password":"Password123#","business_ids":null}`},
		{"invalid uuid in business_ids", `{"name":"John Doe","email":"john@example.com","password":"Password123#","business_ids":["not-a-uuid"]}`},
		{"password no number", `{"name":"John Doe","email":"john@example.com","password":"Password!@#","business_ids":["` + uuid.New().String() + `"]}`},
		{"password short", `{"name":"John Doe","email":"john@example.com","password":"Pass1","business_ids":["` + uuid.New().String() + `"]}`},
		{"name 1 char", `{"name":"J","email":"john@example.com","password":"Password123#","business_ids":["` + uuid.New().String() + `"]}`},
		{"email invalid", `{"name":"John Doe","email":"not-an-email","password":"Password123#","business_ids":["` + uuid.New().String() + `"]}`},
	}

	for _, tt := range tests {
		e := echo.New()
		req := httptest.NewRequest(http.MethodPost, "/api/team", bytes.NewBufferString(tt.json))
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		rec := httptest.NewRecorder()
		c := e.NewContext(req, rec)

		target := &teamCreateRequest{}
		err := BindAndValidate(c, target)
		if tt.name == "valid" {
			if err != nil {
				t.Fatalf("expected valid payload to pass, got: %v", err)
			}
		} else {
			if err == nil {
				t.Fatalf("expected [%s] to fail validation, but it passed", tt.name)
			}
		}
	}
}
