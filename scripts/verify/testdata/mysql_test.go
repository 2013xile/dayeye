package migrations

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"strings"
	"testing"

	"github.com/2013xile/dayeye/packages/sso"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
)

// Compile every migration with Laravel's real MySQL grammar, recording
// statements at the database/sql boundary without opening a network socket.
type capture struct {
	db.Driver
	sql strings.Builder
}

func (c *capture) Open(db.Config) (*sql.DB, db.Dialect, error) {
	return sql.OpenDB(recorder{sink: &c.sql}), db.MySQL, nil
}

type recorder struct {
	driver.Conn
	sink *strings.Builder
}

func (r recorder) Connect(context.Context) (driver.Conn, error) { return r, nil }
func (r recorder) Driver() driver.Driver                        { return nil }
func (r recorder) Close() error                                 { return nil }
func (r recorder) ExecContext(_ context.Context, q string, _ []driver.NamedValue) (driver.Result, error) {
	r.sink.WriteString(q + "\n")
	return driver.RowsAffected(0), nil
}

func TestMySQLBlueprints(t *testing.T) {
	c := &capture{Driver: mysql.Driver}
	d, err := db.Open(db.Config{URL: "mysql://localhost/test"}, c)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	for _, m := range All {
		if err := m.Run(d.Context(t.Context())); err != nil {
			t.Fatal(m.Name, err)
		}
	}
	if err := sso.Migration().Run(d.Context(t.Context())); err != nil {
		t.Fatal(err)
	}
	ddl := c.sql.String()
	if strings.Contains(ddl, "create table `settings`") {
		t.Fatal("unexpected settings table")
	}
	wantDDL := []string{"create table `users`", "create table `sessions`", "`id` varchar(64)", "`email` varchar(254)", "`provider` varchar(384)", "`subject` varchar(255)", "(`provider`, `subject`)", "`token` varchar(128)", "`data` blob", "sessions_expiry", "utf8mb4_bin"}
	for _, m := range All {
		if m.Name == "002_crm" {
			wantDDL = append(wantDDL, "customer_queue", "history", "`created_at` varchar(40)", "`owner_id` varchar(64)", "`next_follow_up_on` varchar(10)", "`demo_marker`", "`audit_events`")
		}
	}
	for _, want := range wantDDL {
		if !strings.Contains(ddl, want) {
			t.Errorf("missing %q in %s", want, ddl)
		}
	}
}
