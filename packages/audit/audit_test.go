package audit

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
)

func TestMetadata(t *testing.T) {
	keys := []string{"newPASSWORD", "clientSecret", "idToken", "Cookie", "Authorization", "my_API_key", "apiKey", "Private_KEY_file"}
	nested := map[string]string{"public": "visible"}
	for _, key := range keys {
		nested[key] = "sensitive"
	}
	text, err := encodeMetadata(map[string]any{
		"changes": []map[string]string{nested}, "number": int64(9007199254740993),
	})
	if err != nil || strings.Count(*text, "[REDACTED]") != len(keys) || strings.Contains(*text, "sensitive") ||
		!strings.Contains(*text, "visible") || !strings.Contains(*text, "9007199254740993") || nested["Cookie"] != "sensitive" {
		t.Fatalf("redaction or copy failed: %v", err)
	}
	if _, err := encodeMetadata(map[string]any{"bad": make(chan int)}); err == nil {
		t.Fatal("accepted invalid metadata")
	}
}

func testStore(t *testing.T, dsn string, driver db.Driver) {
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	d, err := db.Open(db.Config{URL: dsn}, driver)
	check(err)
	t.Cleanup(func() { d.Close() })
	_, err = (db.Migrator{DB: d, Migrations: []db.Migration{Migration()}}).Migrate(ctx)
	check(err)
	s := NewStore(d)
	list := func(f Filter) []Entry {
		t.Helper()
		rows, err := s.List(ctx, f)
		check(err)
		return rows
	}
	if rows := list(Filter{}); rows == nil || len(rows) != 0 {
		t.Fatal(rows)
	}
	if err := s.Record(ctx, Entry{Metadata: map[string]any{"bad": func() {}}}); err == nil {
		t.Fatal("expected encoding error")
	}
	if err := s.Record(ctx, Entry{OccurredAt: "yesterday"}); err == nil {
		t.Fatal("expected invalid date")
	}
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	e := Entry{OccurredAt: at.Format(timestamp), ActorType: ActorAdmin, ActorID: "u", ActorName: "Ada", Action: "instance.create",
		TargetType: "instance", TargetID: "i", TargetName: "my-app", RequestID: "req", IP: "::1",
		Metadata: map[string]any{"data": []any{map[string]any{"token": "never-store", "label": "café"}}}}
	check(s.Record(ctx, e))
	raw, err := d.SelectOne[string](ctx, "SELECT metadata FROM audit_logs")
	check(err)
	if strings.Contains(raw, "never-store") {
		t.Fatal("unredacted storage")
	}
	rows := list(Filter{})
	if len(rows) != 1 || rows[0].ID < 1 {
		t.Fatal(rows)
	}
	e.ID, e.Outcome = rows[0].ID, OutcomeOK
	e.Metadata["data"].([]any)[0].(map[string]any)["token"] = "[REDACTED]"
	if !reflect.DeepEqual(rows[0], e) {
		t.Fatalf("got %#v want %#v", rows[0], e)
	}
	check(s.Record(ctx, Entry{ActorType: ActorSystem, Action: "task.run", Outcome: OutcomeDenied}))
	rows = list(Filter{Limit: 1})
	if len(rows) != 1 || rows[0].Metadata != nil || rows[0].ID <= e.ID {
		t.Fatal(rows)
	}
	now, err := time.Parse(time.RFC3339Nano, rows[0].OccurredAt)
	check(err)
	if time.Since(now) > time.Minute {
		t.Fatal(now)
	}
	for _, f := range []Filter{{ActorType: ActorAdmin}, {ActorID: "u"}, {Action: e.Action}, {TargetType: e.TargetType}, {TargetID: "i"}, {Outcome: OutcomeOK}, {BeforeID: rows[0].ID}} {
		if got := list(f); len(got) != 1 || got[0].ID != e.ID {
			t.Fatalf("%+v: %+v", f, got)
		}
	}
	if len(list(Filter{ActorID: "u", Outcome: OutcomeDenied})) != 0 {
		t.Fatal("expected AND")
	}
	rollback := errors.New("rollback")
	err = db.Transaction(d.Context(ctx), func(tx context.Context) error {
		if err := s.Record(tx, Entry{Outcome: OutcomeFailed}); err != nil {
			return err
		}
		got, err := s.List(tx, Filter{})
		if err != nil {
			return err
		}
		if len(got) != 3 {
			return errors.New("missing transaction entry")
		}
		return rollback
	})
	if !errors.Is(err, rollback) || len(list(Filter{})) != 2 {
		t.Fatal("rollback", err)
	}
	for i, count := range []int64{0, 1} {
		n, err := s.Prune(ctx, at.Add(time.Duration(i)).In(time.FixedZone("east", 3600)))
		check(err)
		if n != count {
			t.Fatal(n)
		}
	}
	check(db.Transaction(d.Context(ctx), func(tx context.Context) error {
		for range 500 {
			if err := s.Record(tx, Entry{Action: "test.record"}); err != nil {
				return err
			}
		}
		return nil
	}))
	if len(list(Filter{})) != 50 || len(list(Filter{Limit: 501})) != 500 {
		t.Fatal("incorrect limits")
	}
	if _, err := d.Exec(ctx, "UPDATE audit_logs SET metadata='invalid' WHERE id=?", rows[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.List(ctx, Filter{Outcome: OutcomeDenied}); err == nil {
		t.Fatal("expected corrupt metadata error")
	}
}
