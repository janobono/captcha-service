package common

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func TestNewUUID(t *testing.T) {
	id := NewUUID()
	if !id.Valid {
		t.Fatal("expected valid UUID")
	}
	if id.String() == "" {
		t.Fatal("expected non-empty UUID string")
	}

	parsed, err := StringToPgUUID(id.String())
	if err != nil {
		t.Fatal(err)
	}
	if parsed != id {
		t.Fatalf("expected parsed UUID %v, got %v", id, parsed)
	}
}

func TestToPgUUID(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		id := ToPgUUID(nil)
		if id.Valid {
			t.Fatal("expected invalid UUID")
		}
	})

	t.Run("value", func(t *testing.T) {
		original := openapi_types.UUID(NewUUID().Bytes)

		id := ToPgUUID(&original)
		if !id.Valid {
			t.Fatal("expected valid UUID")
		}
		if id.Bytes != [16]byte(original) {
			t.Fatalf("expected UUID bytes %v, got %v", [16]byte(original), id.Bytes)
		}
	})
}

func TestFromPgUUID(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		id := FromPgUUID(pgtype.UUID{})
		if id != nil {
			t.Fatalf("expected nil UUID, got %v", *id)
		}
	})

	t.Run("value", func(t *testing.T) {
		original := NewUUID()

		id := FromPgUUID(original)
		if id == nil {
			t.Fatal("expected UUID")
		}
		if [16]byte(*id) != original.Bytes {
			t.Fatalf("expected UUID bytes %v, got %v", original.Bytes, [16]byte(*id))
		}
	})
}

func TestStringToPgUUID(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		_, err := StringToPgUUID("invalid-uuid")
		if err == nil {
			t.Fatal("expected parse error")
		}
	})

	t.Run("value", func(t *testing.T) {
		original := NewUUID()

		id, err := StringToPgUUID(original.String())
		if err != nil {
			t.Fatal(err)
		}
		if id != original {
			t.Fatalf("expected UUID %v, got %v", original, id)
		}
	})
}

func TestTextToStringPtr(t *testing.T) {
	t.Run("invalid", func(t *testing.T) {
		value := TextToStringPtr(pgtype.Text{})
		if value != nil {
			t.Fatalf("expected nil string, got %q", *value)
		}
	})

	t.Run("value", func(t *testing.T) {
		value := TextToStringPtr(pgtype.Text{String: "abc", Valid: true})
		if value == nil {
			t.Fatal("expected string pointer")
		}
		if *value != "abc" {
			t.Fatalf("expected %q, got %q", "abc", *value)
		}
	})
}

func TestStringPtrToText(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		value := StringPtrToText(nil)
		if value.Valid {
			t.Fatal("expected invalid text")
		}
	})

	t.Run("value", func(t *testing.T) {
		text := "abc"

		value := StringPtrToText(&text)
		if !value.Valid {
			t.Fatal("expected valid text")
		}
		if value.String != text {
			t.Fatalf("expected %q, got %q", text, value.String)
		}
	})
}

func TestEmailToString(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		value := EmailToString(nil)
		if value != "" {
			t.Fatalf("expected empty string, got %q", value)
		}
	})

	t.Run("value", func(t *testing.T) {
		email := openapi_types.Email("user@example.com")

		value := EmailToString(&email)
		if value != string(email) {
			t.Fatalf("expected %q, got %q", string(email), value)
		}
	})
}

func TestStringToEmailPtr(t *testing.T) {
	value := StringToEmailPtr("user@example.com")
	if value == nil {
		t.Fatal("expected email pointer")
	}
	if *value != openapi_types.Email("user@example.com") {
		t.Fatalf("expected %q, got %q", "user@example.com", *value)
	}
}

func TestTimestampUTC(t *testing.T) {
	input := time.Date(2026, time.September, 14, 12, 34, 56, 987654321, time.FixedZone("UTC+2", 2*60*60))

	value := TimestampUTC(input)
	if !value.Valid {
		t.Fatal("expected valid timestamp")
	}

	expected := time.Date(2026, time.September, 14, 10, 34, 56, 0, time.UTC)
	if !value.Time.Equal(expected) {
		t.Fatalf("expected %v, got %v", expected, value.Time)
	}
	if value.Time.Location() != time.UTC {
		t.Fatalf("expected UTC location, got %v", value.Time.Location())
	}
	if value.Time.Nanosecond() != 0 {
		t.Fatalf("expected truncated nanoseconds, got %d", value.Time.Nanosecond())
	}
}
