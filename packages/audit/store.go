package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.laravel.com/db"
)

type Store struct{ d *db.DB }

func NewStore(d *db.DB) *Store { return &Store{d: d} }

func redact(value any) {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			lower := strings.ToLower(key)
			for _, part := range []string{"password", "secret", "token", "cookie", "authorization", "api_key", "apikey", "private_key"} {
				if strings.Contains(lower, part) {
					v[key] = "[REDACTED]"
					break
				}
			}
			redact(item)
		}
	case []any:
		for _, item := range v {
			redact(item)
		}
	}
}

// Normalize typed maps, slices and structs without mutating caller-owned values.
func encodeMetadata(metadata map[string]any) (*string, error) {
	if metadata == nil {
		return nil, nil
	}
	raw, err := json.Marshal(metadata)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var data map[string]any
	if err := dec.Decode(&data); err != nil {
		return nil, err
	}
	redact(data)
	raw, err = json.Marshal(data)
	if err != nil {
		return nil, err
	}
	text := string(raw)
	return &text, nil
}

// Fixed-width UTC fractions preserve chronological order in a string index.
const timestamp = "2006-01-02T15:04:05.000000000Z"

// Record appends an entry, participating in the transaction carried by ctx.
func (s *Store) Record(ctx context.Context, e Entry) error {
	at := time.Now()
	if e.OccurredAt != "" {
		var err error
		at, err = time.Parse(time.RFC3339Nano, e.OccurredAt)
		if err != nil {
			return err
		}
	}
	if e.Outcome == "" {
		e.Outcome = OutcomeOK
	}
	metadata, err := encodeMetadata(e.Metadata)
	if err != nil {
		return err
	}
	_, err = s.d.Within(ctx).Exec(ctx, `INSERT INTO audit_logs
		(occurred_at,actor_type,actor_id,actor_name,action,target_type,target_id,target_name,outcome,request_id,ip,metadata)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)`, at.UTC().Format(timestamp), e.ActorType, e.ActorID, e.ActorName,
		e.Action, e.TargetType, e.TargetID, e.TargetName, e.Outcome, e.RequestID, e.IP, metadata)
	return err
}

// List returns the newest IDs first, with a default limit of 50 and a maximum of 500.
func (s *Store) List(ctx context.Context, f Filter) ([]Entry, error) {
	query := "SELECT * FROM audit_logs WHERE 1=1"
	var args []any
	for _, field := range []struct{ column, value string }{
		{"actor_type", f.ActorType}, {"actor_id", f.ActorID}, {"action", f.Action},
		{"target_type", f.TargetType}, {"target_id", f.TargetID}, {"outcome", f.Outcome},
	} {
		if field.value != "" {
			query += " AND " + field.column + "=?"
			args = append(args, field.value)
		}
	}
	if f.BeforeID > 0 {
		query += " AND id<?"
		args = append(args, f.BeforeID)
	}
	if f.Limit <= 0 {
		f.Limit = 50
	}
	args = append(args, min(f.Limit, 500))
	rows, err := s.d.Within(ctx).Select[struct {
		Entry
		Metadata *string
	}](ctx, query+" ORDER BY id DESC LIMIT ?", args...)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, 0, len(rows))
	for _, row := range rows {
		if row.Metadata != nil {
			if err := json.Unmarshal([]byte(*row.Metadata), &row.Entry.Metadata); err != nil {
				return nil, err
			}
		}
		entries = append(entries, row.Entry)
	}
	return entries, nil
}

// Prune deletes only events strictly older than before.
func (s *Store) Prune(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.d.Within(ctx).Exec(ctx, "DELETE FROM audit_logs WHERE occurred_at<?", before.UTC().Format(timestamp))
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
