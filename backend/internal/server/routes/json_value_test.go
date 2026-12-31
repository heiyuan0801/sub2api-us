package routes

import "testing"

func requireJSONValue[T any](t testing.TB, value any) T {
	t.Helper()
	parsed, ok := value.(T)
	if !ok {
		t.Fatalf("expected JSON value of type %T, got %T", parsed, value)
	}
	return parsed
}
