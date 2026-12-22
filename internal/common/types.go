package common

import (
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

func NewUUID() pgtype.UUID {
	return pgtype.UUID{
		Bytes: uuid.New(),
		Valid: true,
	}
}

func ToPgUUID(id *openapi_types.UUID) pgtype.UUID {
	if id == nil {
		return pgtype.UUID{Valid: false}
	}

	return pgtype.UUID{
		Bytes: [16]byte(*id),
		Valid: true,
	}
}

func FromPgUUID(id pgtype.UUID) *openapi_types.UUID {
	if !id.Valid {
		return nil
	}

	result := openapi_types.UUID(id.Bytes)
	return &result
}

func StringToPgUUID(s string) (pgtype.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return pgtype.UUID{}, err
	}

	return pgtype.UUID{
		Bytes: [16]byte(id),
		Valid: true,
	}, nil
}

func TextToStringPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}

	return &t.String
}

func StringPtrToText(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}

	return pgtype.Text{
		String: *s,
		Valid:  true,
	}
}

func EmailToString(email *openapi_types.Email) string {
	if email == nil {
		return ""
	}

	return string(*email)
}

func StringToEmailPtr(s string) *openapi_types.Email {
	email := openapi_types.Email(s)
	return &email
}

func TimestampUTC(t time.Time) pgtype.Timestamptz {
	result := pgtype.Timestamptz{}
	err := result.Scan(t.UTC().Truncate(time.Second))
	if err != nil {
		log.Fatal(err)
	}
	return result
}
