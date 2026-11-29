package database

import (
	"context"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
)

// GORM runs a subquery's callbacks in DryRun mode to build its SQL. No query
// is sent, so no span may be recorded for it.
func TestTracing_SubqueryIsNotASpan(t *testing.T) {
	spans := useInMemoryTracer(t)
	inst := openTracedSQLite(t, Config{})
	spans.Reset()
	ctx, parent := otel.Tracer("test").Start(context.Background(), "request")
	sub := inst.DB.Model(&tracedRow{}).Select("id").Where("name = ?", "a")
	var rows []tracedRow
	if err := inst.DB.WithContext(ctx).Where("id IN (?)", sub).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	parent.End()

	var got []string
	for _, s := range spans.GetSpans() {
		if s.Name != "request" {
			got = append(got, s.Name)
			if !s.Parent.SpanID().IsValid() {
				t.Errorf("root span %q recorded for a statement that never ran", s.Name)
			}
		}
	}
	if len(got) != 1 || got[0] != "SELECT traced_rows" {
		t.Fatalf("spans = %v, want exactly [SELECT traced_rows]", got)
	}
}

func TestTracing_AliasedTableUsesTheTableName(t *testing.T) {
	spans := useInMemoryTracer(t)
	inst := openTracedSQLite(t, Config{})
	spans.Reset()
	var rows []tracedRow
	if err := inst.DB.WithContext(context.Background()).Table("traced_rows AS r").Where("r.id = ?", "x").Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	got := spans.GetSpans()
	if len(got) != 1 || got[0].Name != "SELECT traced_rows" {
		t.Fatalf("span names = %v, want [SELECT traced_rows]", got)
	}
	for _, a := range got[0].Attributes {
		if a.Key == "db.collection.name" && a.Value.AsString() != "traced_rows" {
			t.Errorf("db.collection.name = %q, want traced_rows", a.Value.AsString())
		}
	}
}

func TestTracing_RawStatementIsNamedByItsOperation(t *testing.T) {
	spans := useInMemoryTracer(t)
	inst := openTracedSQLite(t, Config{})
	spans.Reset()
	if err := inst.DB.WithContext(context.Background()).Exec("UPDATE traced_rows SET name = ? WHERE id = ?", "b", "1").Error; err != nil {
		t.Fatal(err)
	}
	got := spans.GetSpans()
	if len(got) != 1 || got[0].Name != "UPDATE" {
		t.Fatalf("span names = %v, want [UPDATE]", got)
	}
}

func TestPanelEvents_SubqueryEmitsNothing(t *testing.T) {
	inst := openTracedSQLite(t, Config{})
	drain := func() {
		for {
			select {
			case <-inst.events:
			default:
				return
			}
		}
	}
	drain()
	sub := inst.DB.Model(&tracedRow{}).Select("id")
	var rows []tracedRow
	if err := inst.DB.Where("id IN (?)", sub).Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	var n int
	timeout := time.After(50 * time.Millisecond)
	for {
		select {
		case <-inst.events:
			n++
		case <-timeout:
			if n != 1 {
				t.Fatalf("panel events = %d, want 1 (the subquery must not emit one)", n)
			}
			return
		}
	}
}
