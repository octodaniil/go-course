package errkinds

import (
	"errors"
	"fmt"
	"io"
	"testing"
)

func TestKindString(t *testing.T) {
	tests := []struct {
		k    Kind
		want string
	}{
		{Other, "other"}, {NotFound, "not found"}, {Invalid, "invalid"},
		{Permission, "permission denied"}, {Internal, "internal"}, {Kind(99), "unknown"}, {Kind(-1), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.k.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, ожидалось %q", int(tt.k), got, tt.want)
		}
	}
}

func TestErrorText(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"всё есть", E("users.Get", NotFound, io.EOF), "users.Get: not found: EOF"},
		{"без класса", E("db.Query", Other, io.EOF), "db.Query: EOF"},
		{"без причины", E("auth.Check", Permission, nil), "auth.Check: permission denied"},
		{"без операции", E("", Invalid, errors.New("bad id")), "invalid: bad id"},
		{"вложенная", E("api.GetUser", Other, E("users.Get", NotFound, nil)), "api.GetUser: users.Get: not found"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err == nil {
				t.Fatal("E вернул nil")
			}
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, ожидалось %q", got, tt.want)
			}
		})
	}
}

func TestUnwrap(t *testing.T) {
	err := E("files.Read", Internal, io.ErrUnexpectedEOF)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("errors.Is(err, io.ErrUnexpectedEOF) = false: нужен Unwrap")
	}
	var e *Error
	if !errors.As(fmt.Errorf("ctx: %w", err), &e) || e.Op != "files.Read" {
		t.Errorf("errors.As должен находить *Error сквозь обёртки")
	}
}

func TestKindOfAndStatus(t *testing.T) {
	dbErr := errors.New("connection reset")
	tests := []struct {
		name   string
		err    error
		kind   Kind
		status int
		pubMsg string
	}{
		{"nil", nil, Other, 200, ""},
		{"чужая ошибка", io.EOF, Other, 500, "internal error"},
		{"not found", E("users.Get", NotFound, nil), NotFound, 404, "not found"},
		{"invalid", E("users.Create", Invalid, errors.New("empty name")), Invalid, 400, "invalid"},
		{"permission", E("admin.Delete", Permission, nil), Permission, 403, "permission denied"},
		{"internal", E("db.Query", Internal, dbErr), Internal, 500, "internal error"},
		{"класс глубже в цепочке", E("api.Get", Other, fmt.Errorf("svc: %w", E("repo.Find", NotFound, dbErr))), NotFound, 404, "not found"},
		{"внешний класс важнее", E("api.Get", Permission, E("repo.Find", NotFound, nil)), Permission, 403, "permission denied"},
		{"обёрнута fmt.Errorf", fmt.Errorf("handler: %w", E("x", Invalid, nil)), Invalid, 400, "invalid"},
		{"все Other", E("a", Other, E("b", Other, dbErr)), Other, 500, "internal error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := KindOf(tt.err); got != tt.kind {
				t.Errorf("KindOf(%v) = %v, ожидалось %v", tt.err, got, tt.kind)
			}
			if got := HTTPStatus(tt.err); got != tt.status {
				t.Errorf("HTTPStatus(%v) = %d, ожидалось %d", tt.err, got, tt.status)
			}
			if got := PublicMessage(tt.err); got != tt.pubMsg {
				t.Errorf("PublicMessage(%v) = %q, ожидалось %q", tt.err, got, tt.pubMsg)
			}
		})
	}
}
