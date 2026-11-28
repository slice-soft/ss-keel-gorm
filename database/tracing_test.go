package database

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

type tracedRow struct {
	ID   string `gorm:"primaryKey"`
	Name string
}

func useInMemoryTracer(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	spans := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(spans))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		_ = tp.Shutdown(context.Background())
	})
	return spans
}

func openTracedSQLite(t *testing.T, cfg Config) *DBinstance {
	t.Helper()
	cfg.Engine = EngineSQLite
	cfg.Database = filepath.Join(t.TempDir(), "traced.db")
	db, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.DB.AutoMigrate(&tracedRow{}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestNew_QueriesBecomeChildSpans(t *testing.T) {
	spans := useInMemoryTracer(t)
	db := openTracedSQLite(t, Config{})
	spans.Reset()

	ctx, parent := otel.Tracer("test").Start(context.Background(), "GET /rows/:id")
	if err := db.DB.WithContext(ctx).Create(&tracedRow{ID: "1", Name: "secret-value"}).Error; err != nil {
		t.Fatal(err)
	}
	var row tracedRow
	if err := db.DB.WithContext(ctx).First(&row, "id = ?", "1").Error; err != nil {
		t.Fatal(err)
	}
	parent.End()

	var queries int
	names := map[string]bool{}
	for _, s := range spans.GetSpans() {
		names[s.Name] = true
		if s.Name == "GET /rows/:id" {
			continue
		}
		queries++
		if s.Parent.SpanID() != parent.SpanContext().SpanID() {
			t.Errorf("span %q is not a child of the request span", s.Name)
		}
		for _, a := range s.Attributes {
			if a.Key == "db.system" && a.Value.AsString() != "sqlite" {
				t.Errorf("db.system = %q, want sqlite", a.Value.AsString())
			}
			if strings.Contains(a.Value.Emit(), "secret-value") {
				t.Errorf("span %q leaks a query variable in %s", s.Name, a.Key)
			}
		}
	}
	if !names["INSERT traced_rows"] || !names["SELECT traced_rows"] {
		t.Errorf("span names = %v, want INSERT traced_rows and SELECT traced_rows", names)
	}
	if queries < 2 {
		t.Fatalf("expected a span per query, got %d: %+v", queries, spans.GetSpans())
	}
}

func TestNew_DisableTracing(t *testing.T) {
	spans := useInMemoryTracer(t)
	db := openTracedSQLite(t, Config{DisableTracing: true})
	spans.Reset()

	if err := db.DB.WithContext(context.Background()).Create(&tracedRow{ID: "2"}).Error; err != nil {
		t.Fatal(err)
	}
	if n := len(spans.GetSpans()); n != 0 {
		t.Fatalf("expected no spans with DisableTracing, got %d", n)
	}
}

func TestNew_FailedQueryMarksSpanError(t *testing.T) {
	spans := useInMemoryTracer(t)
	db := openTracedSQLite(t, Config{})
	spans.Reset()

	_ = db.DB.WithContext(context.Background()).Exec("SELECT * FROM missing_table").Error
	_ = db.DB.WithContext(context.Background()).First(&tracedRow{}, "id = ?", "nope").Error

	var errorSpans, notFoundSpans int
	for _, s := range spans.GetSpans() {
		if s.Status.Code.String() == "Error" {
			errorSpans++
		}
		if s.Name == "SELECT traced_rows" && s.Status.Code.String() == "Unset" {
			notFoundSpans++
		}
	}
	if errorSpans != 1 {
		t.Errorf("error spans = %d, want 1 (the missing table)", errorSpans)
	}
	if notFoundSpans != 1 {
		t.Errorf("record-not-found must not be an error span")
	}
}
