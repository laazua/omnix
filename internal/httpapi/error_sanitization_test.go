package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"omnix/internal/domain"
)

func TestInternalAPIErrorSanitized(t *testing.T) {
	rr := httptest.NewRecorder()
	a := &App{}
	a.internalAPIError(rr, errors.New("sql: secret detail /tmp/db"))
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d", rr.Code)
	}
	body := rr.Body.String()
	if strings.Contains(body, "secret detail") || strings.Contains(body, "sql:") || strings.Contains(body, "/tmp/db") {
		t.Fatalf("leaked internal detail: %s", body)
	}
	if !strings.Contains(body, "内部错误") {
		t.Fatalf("missing generic message: %s", body)
	}
}

func TestBadRequestErrorValidationPassThrough(t *testing.T) {
	rr := httptest.NewRecorder()
	a := &App{}
	a.badRequestError(rr, domain.NewValidationError("密码强度不足"))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rr.Code)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "密码强度不足") {
		t.Fatalf("expected validation message: %s", body)
	}
}

func TestBadRequestErrorHidesInternal(t *testing.T) {
	rr := httptest.NewRecorder()
	a := &App{}
	a.badRequestError(rr, errors.New("pq: duplicate key value violates unique constraint"))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", rr.Code)
	}
	body := rr.Body.String()
	if strings.Contains(body, "pq:") || strings.Contains(body, "duplicate key") {
		t.Fatalf("leaked internal detail: %s", body)
	}
	if !strings.Contains(body, "请求参数错误") {
		t.Fatalf("missing generic message: %s", body)
	}
}
