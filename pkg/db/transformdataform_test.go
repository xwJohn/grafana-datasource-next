package db

import "testing"

func ptr[T any](v T) *T {
	return &v
}

func TestFindTextValueColumns(t *testing.T) {
	testColIdx, valueColIdx, ok := findTextValueColumns([]string{"__text", "__value"})
	if !ok {
		t.Fatal("expected __text/__value columns to be recognized")
	}
	if testColIdx != 0 || valueColIdx != 1 {
		t.Fatalf("unexpected column indexes: text=%d value=%d", testColIdx, valueColIdx)
	}
}

func TestFindTextValueColumnsCaseInsensitive(t *testing.T) {
	testColIdx, valueColIdx, ok := findTextValueColumns([]string{"ID", " __TEXT ", "__VALUE"})
	if !ok {
		t.Fatal("expected case-insensitive __text/__value columns to be recognized")
	}
	if testColIdx != 1 || valueColIdx != 2 {
		t.Fatalf("unexpected column indexes: text=%d value=%d", testColIdx, valueColIdx)
	}
}

func TestConvertTextValueColumns(t *testing.T) {
	texts := []*string{ptr("alpha"), ptr("beta")}
	values := []*int{ptr(1), ptr(2)}

	out, err := convertTextValueColumns(texts, values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("unexpected output length: %d", len(out))
	}

	if out[0]["text"] != "alpha" {
		t.Fatalf("unexpected first text: %v", out[0]["text"])
	}
	if out[1]["text"] != "beta" {
		t.Fatalf("unexpected second text: %v", out[1]["text"])
	}
}

func TestConvertValuesNilPointerDoesNotPanic(t *testing.T) {
	var nilStr *string
	values := []*string{nilStr, ptr("ok")}

	out, err := convertValues(values)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("unexpected output length: %d", len(out))
	}
	if out[0]["text"] != "" {
		t.Fatalf("unexpected nil text rendering: %v", out[0]["text"])
	}
}
