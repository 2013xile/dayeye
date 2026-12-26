package server

import (
	"context"
	"crypto/rand"
	"github.com/2013xile/dayeye/core/auth"
	"go.laravel.com/db"

	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

type Customer struct {
	ID             string  `json:"id"`
	Name           string  `json:"name"`
	OwnerID        string  `json:"ownerId"`
	OwnerName      string  `json:"ownerName"`
	Stage          string  `json:"stage"`
	NextFollowUpOn *string `json:"nextFollowUpOn"`
	Version        int     `json:"version"`
	LastNote       string  `json:"lastNote"`
	UpdatedAt      string  `json:"updatedAt"`
}
type FollowUp struct {
	ID             string  `json:"id"`
	ActorID        string  `json:"actorId"`
	ActorName      string  `json:"actorName"`
	Note           string  `json:"note"`
	Stage          string  `json:"stage"`
	NextFollowUpOn *string `json:"nextFollowUpOn"`
	CreatedAt      string  `json:"createdAt"`
}
type counts struct {
	All     int `json:"all"`
	Overdue int `json:"overdue"`
	Today   int `json:"today"`
}

var stages = []string{"new", "contacted", "quoted", "sampled", "negotiating", "won"}

func scope(u User) (string, []any) {
	switch u.Role {
	case "admin":
		return "1=1", nil
	case "sales":
		return "owner_id=?", []any{u.ID}
	case "manager":
		return "owner_id IN (SELECT id FROM users WHERE team_id=? AND team_id<>'')", []any{u.TeamID}
	default:
		return "1=0", nil
	}
}
func canWriteCustomers(u User) bool {
	return u.Role == "sales" || u.Role == "admin"
}

const projection = `SELECT id,name,owner_id,(SELECT display_name FROM users WHERE users.id=customers.owner_id) AS owner_name,stage,next_follow_up_on,version,updated_at,
 COALESCE((SELECT note FROM follow_ups WHERE customer_id=customers.id ORDER BY created_at DESC,id DESC LIMIT 1),'') AS last_note FROM customers WHERE `

func visible(ctx context.Context, d *db.DB, u User, id string) (Customer, error) {
	where, args := scope(u)
	return d.SelectOne[Customer](ctx, projection+where+" AND id=?", append(args, id)...)
}
func (a *app) customers(ctx context.Context, in *listInput) (*response[customerPage], error) {
	u, _ := auth.Actor[User](ctx)
	limit, offset := min(in.Limit, 100), in.Cursor
	where, args := scope(u)
	if name := strings.TrimSpace(in.Q); name != "" {
		where += " AND LOWER(name) LIKE LOWER(?) ESCAPE '!'"
		args = append(args, "%"+strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(name)+"%")
	}
	if stage := in.Stage; stage != "" {
		if !slices.Contains(stages, stage) {
			return nil, failure(422, "stage")
		}
		where += " AND stage=?"
		args = append(args, stage)
	}
	today := a.now().Format(time.DateOnly)
	totals, e := a.d.SelectOne[counts](ctx, `SELECT count(*) AS "all", count(CASE WHEN next_follow_up_on<? THEN 1 END) AS overdue,count(CASE WHEN next_follow_up_on=? THEN 1 END) AS today FROM customers WHERE `+where, append([]any{today, today}, args...)...)
	if e != nil {
		return nil, failure(500)
	}
	switch in.Due {
	case "", "all":
	case "overdue":
		where += " AND next_follow_up_on<?"
		args = append(args, today)
	case "today":
		where += " AND next_follow_up_on=?"
		args = append(args, today)
	default:
		return nil, failure(422, "due")
	}
	items, e := a.d.Select[Customer](ctx, projection+where+" ORDER BY next_follow_up_on IS NULL,next_follow_up_on,id LIMIT ? OFFSET ?", append(args, limit+1, offset)...)
	if e != nil {
		return nil, failure(500)
	}
	next := ""
	if len(items) > limit {
		items = items[:limit]
		next = strconv.Itoa(offset + limit)
	}
	var owners []User
	if u.Role == "admin" {
		owners, e = a.d.Select[User](ctx, "SELECT id,display_name FROM users WHERE role='sales' ORDER BY display_name")
		if e != nil {
			return nil, failure(500)
		}
	}
	return ok(customerPage{append([]Customer{}, items...), next, totals, today, owners})
}
func (a *app) details(ctx context.Context, in *detailInput) (*response[history], error) {
	u, _ := auth.Actor[User](ctx)
	c, e := visible(ctx, a.d, u, in.ID)
	if e != nil {
		return nil, queryError(e)
	}
	limit, offset := min(in.Limit, 100), in.Cursor
	rows, e := a.d.Select[FollowUp](ctx, `SELECT f.id,actor_id,display_name AS actor_name,note,stage,next_follow_up_on,created_at FROM follow_ups f JOIN users ON users.id=f.actor_id WHERE customer_id=? ORDER BY created_at DESC,f.id DESC LIMIT ? OFFSET ?`, c.ID, limit+1, offset)
	if e != nil {
		return nil, failure(500)
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.Itoa(offset + limit)
	}
	return ok(history{c, append([]FollowUp{}, rows...), next})
}
func validDate(date *string, now time.Time) bool {
	if date == nil {
		return false
	}
	_, e := time.Parse(time.DateOnly, *date)
	return e == nil && *date >= now.Format(time.DateOnly)
}
func (a *app) createCustomer(ctx context.Context, in *createInput) (*response[Customer], error) {
	u, _ := auth.Actor[User](ctx)
	if !canWriteCustomers(u) {
		return nil, failure(403)
	}
	p := in.Body
	now := a.now()
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || utf8.RuneCountInString(p.Name) > 120 {
		return nil, failure(422, "name")
	}
	if !validDate(p.NextFollowUpOn, now) {
		return nil, failure(422, "nextFollowUpOn")
	}
	if u.Role == "sales" {
		p.OwnerID = u.ID
	}
	if _, e := a.d.SelectOne[string](ctx, "SELECT id FROM users WHERE role='sales' AND id=?", p.OwnerID); e != nil {
		if db.IsNotFound(e) {
			return nil, failure(422, "ownerId")
		}
		return nil, failure(500)
	}
	id, at := rand.Text(), stamp(now)
	_, e := a.d.Exec(ctx, "INSERT INTO customers VALUES(?,?,?,'new',?,1,?,?)", id, p.Name, p.OwnerID, *p.NextFollowUpOn, at, at)
	if e != nil {
		return nil, failure(500)
	}
	c, e := visible(ctx, a.d, u, id)
	if e != nil {
		return nil, queryError(e)
	}
	return ok(c)
}
func (a *app) follow(ctx context.Context, in *followInput) (*response[saved], error) {
	u, _ := auth.Actor[User](ctx)
	id := in.ID
	tx, e := a.d.Begin(ctx)
	if e != nil {
		return nil, failure(500)
	}
	defer tx.Rollback(ctx)
	c, e := visible(ctx, tx, u, id)
	if e != nil {
		return nil, queryError(e)
	}
	// Check visibility first so a write cannot reveal another team's customer.
	if !canWriteCustomers(u) {
		return nil, failure(403)
	}
	p := in.Body
	if p.ExpectedVersion != c.Version {
		return nil, failure(409)
	}
	now := a.now()
	p.Note = strings.TrimSpace(p.Note)
	if p.Note == "" || utf8.RuneCountInString(p.Note) > 2000 {
		return nil, failure(422, "note")
	}
	if c.Stage == "won" || slices.Index(stages, p.Stage) < slices.Index(stages, c.Stage) {
		return nil, failure(422, "stage")
	}
	if (p.Stage == "won" && p.NextFollowUpOn != nil) || (p.Stage != "won" && !validDate(p.NextFollowUpOn, now)) {
		return nil, failure(422, "nextFollowUpOn")
	}
	where, args := scope(u)
	at := stamp(now)
	res, e := tx.Exec(ctx, "UPDATE customers SET stage=?,next_follow_up_on=?,version=version+1,updated_at=? WHERE id=? AND version=? AND "+where, append([]any{p.Stage, p.NextFollowUpOn, at, id, p.ExpectedVersion}, args...)...)
	if e != nil {
		return nil, failure(500)
	}
	n, e := res.RowsAffected()
	if e != nil {
		return nil, failure(500)
	}
	if n == 0 {
		if _, e := visible(ctx, tx, u, id); e != nil {
			return nil, queryError(e)
		}
		return nil, failure(409)
	}
	f := FollowUp{rand.Text(), u.ID, u.DisplayName, p.Note, p.Stage, p.NextFollowUpOn, at}
	_, e = tx.Exec(ctx, "INSERT INTO follow_ups VALUES(?,?,?,?,?,?,?)", f.ID, id, u.ID, f.Note, f.Stage, f.NextFollowUpOn, at)
	if e == nil {
		_, e = tx.Exec(ctx, "INSERT INTO audit_events VALUES(?,?,'follow',?,?,?,?)", rand.Text(), u.ID, id, c.Version+1, c.Stage+" -> "+p.Stage, at)
	}
	if e != nil {
		return nil, failure(500)
	}
	updated, e := visible(ctx, tx, u, id)
	if e != nil || tx.Commit(ctx) != nil {
		return nil, failure(500)
	}
	return ok(saved{updated, f})
}
