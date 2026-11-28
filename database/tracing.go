package database

import (
	"errors"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"gorm.io/gorm"
)

const (
	tracerName  = "github.com/slice-soft/ss-keel-gorm"
	spanKey     = "keel:otel_span"
	maxSQLChars = 2048
)

// registerTracing emits an OpenTelemetry client span for every GORM operation,
// as a child of the span in the statement's context (db.WithContext(ctx)).
//
// It uses the global tracer provider, so it costs a no-op until ss-keel-otel
// installs one — and keeps working when the provider is installed after the
// database is opened. The recorded SQL keeps its placeholders; bound values
// are never attached, because they can carry personal data or secrets.
func registerTracing(db *gorm.DB, system string) {
	tracer := otel.Tracer(tracerName)

	before := func(operation string) func(*gorm.DB) {
		return func(tx *gorm.DB) {
			if tx.Statement == nil || tx.Statement.Context == nil {
				return
			}
			ctx, span := tracer.Start(tx.Statement.Context, operation,
				trace.WithSpanKind(trace.SpanKindClient),
				trace.WithAttributes(attribute.String("db.system", system)),
			)
			tx.Statement.Context = ctx
			tx.InstanceSet(spanKey, span)
		}
	}

	after := func(operation string) func(*gorm.DB) {
		return func(tx *gorm.DB) {
			value, ok := tx.InstanceGet(spanKey)
			if !ok {
				return
			}
			span, ok := value.(trace.Span)
			if !ok {
				return
			}
			defer span.End()

			table := tx.Statement.Table
			name := strings.ToUpper(operation)
			if table != "" {
				name += " " + table
				span.SetAttributes(attribute.String("db.collection.name", table))
			}
			span.SetName(name)
			span.SetAttributes(attribute.String("db.operation.name", strings.ToUpper(operation)))
			if sql := tx.Statement.SQL.String(); sql != "" {
				if len(sql) > maxSQLChars {
					sql = sql[:maxSQLChars]
				}
				span.SetAttributes(attribute.String("db.query.text", sql))
			}
			if tx.RowsAffected >= 0 {
				span.SetAttributes(attribute.Int64("db.response.returned_rows", tx.RowsAffected))
			}
			if err := tx.Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
			}
		}
	}

	cb := db.Callback()
	_ = cb.Create().Before("gorm:create").Register("keel:otel_before_create", before("insert"))
	_ = cb.Create().After("gorm:create").Register("keel:otel_after_create", after("insert"))
	_ = cb.Query().Before("gorm:query").Register("keel:otel_before_query", before("select"))
	_ = cb.Query().After("gorm:query").Register("keel:otel_after_query", after("select"))
	_ = cb.Update().Before("gorm:update").Register("keel:otel_before_update", before("update"))
	_ = cb.Update().After("gorm:update").Register("keel:otel_after_update", after("update"))
	_ = cb.Delete().Before("gorm:delete").Register("keel:otel_before_delete", before("delete"))
	_ = cb.Delete().After("gorm:delete").Register("keel:otel_after_delete", after("delete"))
	_ = cb.Row().Before("gorm:row").Register("keel:otel_before_row", before("select"))
	_ = cb.Row().After("gorm:row").Register("keel:otel_after_row", after("select"))
	_ = cb.Raw().Before("gorm:raw").Register("keel:otel_before_raw", before("raw"))
	_ = cb.Raw().After("gorm:raw").Register("keel:otel_after_raw", after("raw"))
}
