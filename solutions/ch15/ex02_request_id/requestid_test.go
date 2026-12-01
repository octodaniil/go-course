package requestid

import (
	"context"
	"testing"
)

func TestRequestID(t *testing.T) {
	ctx := context.Background()
	if id, ok := RequestID(ctx); ok || id != "" {
		t.Errorf("RequestID(Background) = (%q, %v), ожидалось (\"\", false)", id, ok)
	}
	ctx = WithRequestID(ctx, "req-42")
	if id, ok := RequestID(ctx); !ok || id != "req-42" {
		t.Errorf("RequestID = (%q, %v), ожидалось (\"req-42\", true)", id, ok)
	}
	inner := WithRequestID(ctx, "req-43")
	if id, _ := RequestID(inner); id != "req-43" {
		t.Errorf("вложенный RequestID = %q, ожидалось \"req-43\"", id)
	}
	if id, _ := RequestID(ctx); id != "req-42" {
		t.Errorf("внешний контекст изменился: RequestID = %q, ожидалось \"req-42\"", id)
	}
}

func TestEmptyRequestID(t *testing.T) {
	base := WithRequestID(context.Background(), "outer")
	ctx := WithRequestID(base, "")
	if id, ok := RequestID(ctx); !ok || id != "outer" {
		t.Errorf("после WithRequestID(\"\") RequestID = (%q, %v), ожидалось (\"outer\", true)", id, ok)
	}
	if ctx != base {
		t.Error("WithRequestID с пустой строкой должна вернуть исходный ctx")
	}
}

func TestUser(t *testing.T) {
	ctx := context.Background()
	if _, ok := UserFrom(ctx); ok {
		t.Error("UserFrom(Background) вернул ok = true")
	}
	want := User{ID: 7, Name: "ann"}
	ctx = WithUser(WithRequestID(ctx, "r1"), want)
	if u, ok := UserFrom(ctx); !ok || u != want {
		t.Errorf("UserFrom = (%+v, %v), ожидалось (%+v, true)", u, ok, want)
	}
	if id, ok := RequestID(ctx); !ok || id != "r1" {
		t.Errorf("RequestID после WithUser = (%q, %v), ожидалось (\"r1\", true)", id, ok)
	}
}

func TestNoCollisionWithStringKeys(t *testing.T) {
	ctx := context.Background()
	//nolint:staticcheck // намеренно плохой стиль: строковые ключи из «чужого» пакета
	ctx = context.WithValue(ctx, "request_id", "evil")
	ctx = context.WithValue(ctx, "requestID", "evil")
	ctx = context.WithValue(ctx, "user", User{ID: 666, Name: "evil"})
	ctx = context.WithValue(ctx, 0, "evil")
	ctx = context.WithValue(ctx, 1, User{ID: 666})
	if id, ok := RequestID(ctx); ok {
		t.Errorf("RequestID нашёл %q по чужому ключу — ключ должен иметь собственный неэкспортируемый тип", id)
	}
	if u, ok := UserFrom(ctx); ok {
		t.Errorf("UserFrom нашёл %+v по чужому ключу — ключ должен иметь собственный неэкспортируемый тип", u)
	}
	ctx = WithRequestID(ctx, "good")
	if id, _ := RequestID(ctx); id != "good" {
		t.Errorf("RequestID = %q, ожидалось \"good\"", id)
	}
}
