package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound            = errors.New("not found")
	ErrUniqueViolation     = errors.New("unique constraint violation")
	ErrForeignKeyViolation = errors.New("foreign key violation")
	ErrNotNullViolation    = errors.New("not null constraint violation")
	ErrCheckViolation      = errors.New("check constraint violation")
	ErrInvalidDataFormat   = errors.New("invalid data format")
	ErrDeadlock            = errors.New("deadlock detected")
	ErrSerialization       = errors.New("serialization failure")
	ErrTimeout             = errors.New("request timeout or canceled")
	ErrInternalDB          = errors.New("internal database error")
)

func HandleDBError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}

	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return ErrTimeout
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case "23505":
			return ErrUniqueViolation
		case "23503":
			return ErrForeignKeyViolation
		case "23502":
			return ErrNotNullViolation
		case "23514":
			return ErrCheckViolation
		case "22P02":
			return ErrInvalidDataFormat
		case "40P01":
			return ErrDeadlock
		case "40001":
			return ErrSerialization
		}
		return ErrInternalDB
	}

	return err
}
