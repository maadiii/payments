package repo

import (
	"encoding/base64"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	defaultPageSize = 20
	maxPageSize     = 100
)

func maxUUIDv7() string {
	return uuid.UUID{
		0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		0x7f, 0xff,
		0xbf, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
	}.String()
}

func isUniqueViolation(err error) bool {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pgErr.Code == "23505" // unique_violation
	}

	return false
}

func encodeCursor(id string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(id))
}

func decodeCursor(id string) (string, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(id)
	if err != nil {
		return "", fmt.Errorf("%w", err)
	}

	return string(decoded), nil
}
