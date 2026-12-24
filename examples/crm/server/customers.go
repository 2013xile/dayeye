package server

import (
	"context"
	"crypto/rand"
	"github.com/go-chi/chi/v5"
	"go.laravel.com/db"
	"net/http"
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
func (a *app) member(w http.ResponseWriter, r *http.Request) (User, bool) {
	u, ok := a.actor(w, r)
	if ok && !canWriteCustomers(u) && !(u.Role == "manager" && strings.TrimSpace(u.TeamID) != "") {
		fail(w, 403)
		return u, false
	}
	return u, ok
}

const projection = `SELECT id,name,owner_id,(SELECT display_name FROM users WHERE users.id=customers.owner_id) AS owner_name,stage,next_follow_up_on,version,updated_at,
 COALESCE((SELECT note FROM follow_ups WHERE customer_id=customers.id ORDER BY created_at DESC,id DESC LIMIT 1),'') AS last_note FROM customers WHERE `

func visible(ctx context.Context, d *db.DB, u User, id string) (Customer, error) {
	where, args := scope(u)
	return d.SelectOne[Customer](ctx, projection+where+" AND id=?", append(args, id)...)
}
func found(w http.ResponseWriter, e error) bool {
	if e == nil {
		return true
	}
	if db.IsNotFound(e) {
		fail(w, 404)
	} else {
		fail(w, 500)
	}
	return false
}
func page(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	q := r.URL.Query()
	limit, offset := 20, 0
	var e error
	if q.Get("limit") != "" {
		limit, e = strconv.Atoi(q.Get("limit"))
		if e != nil || limit < 1 {
			fail(w, 422, "limit")
			return 0, 0, false
		}
	}
	if q.Get("cursor") != "" {
		offset, e = strconv.Atoi(q.Get("cursor"))
		if e != nil || offset < 0 || offset > 1<<30 {
			fail(w, 422, "cursor")
			return 0, 0, false
		}
	}
	return min(limit, 100), offset, true
}
func (a *app) customers(w http.ResponseWriter, r *http.Request) {
	u, ok := a.member(w, r)
	if !ok {
		return
	}
	limit, offset, ok := page(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	q := r.URL.Query()
	where, args := scope(u)
	if name := strings.TrimSpace(q.Get("q")); name != "" {
		where += " AND LOWER(name) LIKE LOWER(?) ESCAPE '!'"
		args = append(args, "%"+strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(name)+"%")
	}
	if stage := q.Get("stage"); stage != "" {
		if !slices.Contains(stages, stage) {
			fail(w, 422, "stage")
			return
		}
		where += " AND stage=?"
		args = append(args, stage)
	}
	today := a.now().Format(time.DateOnly)
	totals, e := a.d.SelectOne[counts](ctx, `SELECT count(*) AS "all", count(CASE WHEN next_follow_up_on<? THEN 1 END) AS overdue,count(CASE WHEN next_follow_up_on=? THEN 1 END) AS today FROM customers WHERE `+where, append([]any{today, today}, args...)...)
	if e != nil {
		fail(w, 500)
		return
	}
	switch q.Get("due") {
	case "", "all":
	case "overdue":
		where += " AND next_follow_up_on<?"
		args = append(args, today)
	case "today":
		where += " AND next_follow_up_on=?"
		args = append(args, today)
	default:
		fail(w, 422, "due")
		return
	}
	items, e := a.d.Select[Customer](ctx, projection+where+" ORDER BY next_follow_up_on ASC NULLS LAST,id LIMIT ? OFFSET ?", append(args, limit+1, offset)...)
	if e != nil {
		fail(w, 500)
		return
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
			fail(w, 500)
			return
		}
	}
	send(w, 200, map[string]any{"items": append([]Customer{}, items...), "nextCursor": next, "counts": totals, "today": today, "owners": owners})
}
func (a *app) details(w http.ResponseWriter, r *http.Request) {
	u, ok := a.member(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	c, e := visible(ctx, a.d, u, chi.URLParam(r, "id"))
	if !found(w, e) {
		return
	}
	limit, offset, ok := page(w, r)
	if !ok {
		return
	}
	rows, e := a.d.Select[FollowUp](ctx, `SELECT f.id,actor_id,display_name AS actor_name,note,stage,next_follow_up_on,created_at FROM follow_ups f JOIN users ON users.id=f.actor_id WHERE customer_id=? ORDER BY created_at DESC,f.id DESC LIMIT ? OFFSET ?`, c.ID, limit+1, offset)
	if e != nil {
		fail(w, 500)
		return
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		next = strconv.Itoa(offset + limit)
	}
	send(w, 200, map[string]any{"customer": c, "items": append([]FollowUp{}, rows...), "nextCursor": next})
}
func validDate(date *string, now time.Time) bool {
	if date == nil {
		return false
	}
	_, e := time.Parse(time.DateOnly, *date)
	return e == nil && *date >= now.Format(time.DateOnly)
}
func (a *app) createCustomer(w http.ResponseWriter, r *http.Request) {
	u, ok := a.member(w, r)
	if !ok {
		return
	}
	if !canWriteCustomers(u) {
		fail(w, 403)
		return
	}
	var p Customer
	if !decode(w, r, &p) {
		return
	}
	ctx := r.Context()
	now := a.now()
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || utf8.RuneCountInString(p.Name) > 120 {
		fail(w, 422, "name")
		return
	}
	if !validDate(p.NextFollowUpOn, now) {
		fail(w, 422, "nextFollowUpOn")
		return
	}
	if u.Role == "sales" {
		p.OwnerID = u.ID
	}
	if _, e := a.d.SelectOne[string](ctx, "SELECT id FROM users WHERE role='sales' AND id=?", p.OwnerID); e != nil {
		if db.IsNotFound(e) {
			fail(w, 422, "ownerId")
		} else {
			fail(w, 500)
		}
		return
	}
	id, at := rand.Text(), stamp(now)
	_, e := a.d.Exec(ctx, "INSERT INTO customers VALUES(?,?,?,'new',?,1,?,?)", id, p.Name, p.OwnerID, *p.NextFollowUpOn, at, at)
	if e != nil {
		fail(w, 500)
		return
	}
	c, e := visible(ctx, a.d, u, id)
	if found(w, e) {
		send(w, 201, c)
	}
}
func (a *app) follow(w http.ResponseWriter, r *http.Request) {
	u, ok := a.member(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	id := chi.URLParam(r, "id")
	tx, e := a.d.Begin(ctx)
	if e != nil {
		fail(w, 500)
		return
	}
	defer tx.Rollback(ctx)
	c, e := visible(ctx, tx, u, id)
	if !found(w, e) {
		return
	}
	// Check visibility first so a write cannot reveal another team's customer.
	if !canWriteCustomers(u) {
		fail(w, 403)
		return
	}
	var p struct {
		Note, Stage     string
		NextFollowUpOn  *string
		ExpectedVersion int
	}
	if !decode(w, r, &p) {
		return
	}
	if p.ExpectedVersion != c.Version {
		fail(w, 409)
		return
	}
	now := a.now()
	p.Note = strings.TrimSpace(p.Note)
	if p.Note == "" || utf8.RuneCountInString(p.Note) > 2000 {
		fail(w, 422, "note")
		return
	}
	if c.Stage == "won" || slices.Index(stages, p.Stage) < slices.Index(stages, c.Stage) {
		fail(w, 422, "stage")
		return
	}
	if (p.Stage == "won" && p.NextFollowUpOn != nil) || (p.Stage != "won" && !validDate(p.NextFollowUpOn, now)) {
		fail(w, 422, "nextFollowUpOn")
		return
	}
	where, args := scope(u)
	at := stamp(now)
	res, e := tx.Exec(ctx, "UPDATE customers SET stage=?,next_follow_up_on=?,version=version+1,updated_at=? WHERE id=? AND version=? AND "+where, append([]any{p.Stage, p.NextFollowUpOn, at, id, p.ExpectedVersion}, args...)...)
	if e != nil {
		fail(w, 500)
		return
	}
	n, e := res.RowsAffected()
	if e != nil {
		fail(w, 500)
		return
	}
	if n == 0 {
		if _, e := visible(ctx, tx, u, id); found(w, e) {
			fail(w, 409)
		}
		return
	}
	f := FollowUp{rand.Text(), u.ID, u.DisplayName, p.Note, p.Stage, p.NextFollowUpOn, at}
	_, e = tx.Exec(ctx, "INSERT INTO follow_ups VALUES(?,?,?,?,?,?,?)", f.ID, id, u.ID, f.Note, f.Stage, f.NextFollowUpOn, at)
	if e == nil {
		_, e = tx.Exec(ctx, "INSERT INTO audit_events VALUES(?,?,'follow',?,?,?,?)", rand.Text(), u.ID, id, c.Version+1, c.Stage+" -> "+p.Stage, at)
	}
	if e != nil {
		fail(w, 500)
		return
	}
	updated, e := visible(ctx, tx, u, id)
	if e != nil || tx.Commit(ctx) != nil {
		fail(w, 500)
		return
	}
	send(w, 201, map[string]any{"customer": updated, "followUp": f})
}
