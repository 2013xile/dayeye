package server

import (
	"encoding/json"
	"go.laravel.com/db"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	d            *db.DB
	h            http.Handler
	sales, admin *http.Cookie
	now          time.Time
}

func demo(t *testing.T) *fixture {
	z, e := time.LoadLocation("Asia/Shanghai")
	check(t, e)
	f := &fixture{d: probe(t, testURL(t)), now: time.Date(2026, 12, 24, 23, 59, 59, 0, z)}
	f.h, e = New(f.d, origin, nil, func() time.Time { return f.now }, true)
	check(t, e)
	f.sales = f.login(t, "sales")
	f.admin = f.login(t, "admin")
	return f
}
func (f *fixture) login(t *testing.T, role string) *http.Cookie {
	return expect(t, f.h, "POST", "demo/"+role, "", nil, 200).Result().Cookies()[0]
}

type result struct {
	Items      []Customer
	Counts     counts
	NextCursor string
	Customer   Customer
	Today      string
}

func (f *fixture) get(t *testing.T, c *http.Cookie, s string) result {
	t.Helper()
	var v result
	check(t, json.Unmarshal(expect(t, f.h, "GET", "customers"+s, "", c, 200).Body.Bytes(), &v))
	return v
}

const pathFU = "customers/c01/follow-ups"
const update = `{"note":"交期","stage":"sampled","nextFollowUpOn":"2026-12-25","expectedVersion":3}`

func TestB01(t *testing.T) {
	f := demo(t)
	for user, want := range map[*http.Cookie]counts{f.sales: {18, 4, 4}, f.admin: {21, 6, 5}} {
		for _, s := range []string{"", "?due=overdue"} {
			r := f.get(t, user, s)
			if r.Counts != want || s != "" && len(r.Items) != want.Overdue {
				t.Fatalf("%+v", r)
			}
		}
	}
}
func TestB02(t *testing.T) {
	f := demo(t)
	p := `{"name":" Acme ","nextFollowUpOn":"2026-12-25","ownerId":"helin"}`
	expect(t, f.h, "POST", "customers", p, f.sales, 201)
	r := f.get(t, f.sales, "?q=acMe&stage=new")
	if r.Counts.All != 1 || r.Items[0].OwnerID != "linxia" || r.Items[0].Name != "Acme" || r.Items[0].Version != 1 {
		t.Fatal(r)
	}
	expect(t, f.h, "POST", "customers", strings.Replace(p, "helin", "zhouming", 1), f.admin, 422)
	expect(t, f.h, "POST", "customers", p, f.admin, 201)
	if f.get(t, f.admin, "?q=acme").Counts.All != 2 {
		t.Fatal("admin")
	}
}
func TestB03(t *testing.T) {
	f := demo(t)
	for _, s := range []string{"customers/c19", "customers/c19/follow-ups"} {
		expect(t, f.h, "GET", s, "", f.sales, 404)
	}
	expect(t, f.h, "POST", "customers/c21/follow-ups", update, f.sales, 404)
	expect(t, f.h, "GET", "customers", "", nil, 401)
	expect(t, f.h, "POST", pathFU, update, nil, 401)
	if f.get(t, f.sales, "?q=Verona").Counts != (counts{}) {
		t.Fatal("scope")
	}
	_, e := f.d.Exec(t.Context(), "UPDATE users SET role='guest' WHERE id='linxia'")
	check(t, e)
	expect(t, f.h, "GET", "customers", "", f.sales, 403)
	expect(t, f.h, "POST", pathFU, update, f.sales, 403)
}
func (f *fixture) written(t *testing.T) {
	t.Helper()
	r := f.get(t, f.sales, "/c01")
	if r.Customer.Version != 4 || r.Customer.LastNote != "交期" || len(r.Items) != 2 || f.get(t, f.sales, "?due=overdue").Counts.Overdue != 3 {
		t.Fatal(r)
	}
	n, e := f.d.SelectOne[int](t.Context(), "SELECT count(*) FROM audit_events WHERE target_id=? AND actor_id=? AND version=4", "c01", "linxia")
	check(t, e)
	if n != 1 {
		t.Fatal(n)
	}
}
func TestB04(t *testing.T) {
	f := demo(t)
	expect(t, f.h, "POST", pathFU, update, f.sales, 201)
	f.written(t)
	var e error
	f.h, e = New(f.d, origin, nil, func() time.Time { return f.now }, true)
	check(t, e)
	f.sales = f.login(t, "sales")
	f.written(t)
	if len(f.get(t, f.sales, "/c01/follow-ups?limit=1&cursor=1").Items) != 1 {
		t.Fatal("history")
	}
}
func TestB05(t *testing.T) {
	f := demo(t)
	ch := make(chan int, 2)
	for _, c := range []*http.Cookie{f.sales, f.login(t, "sales")} {
		go func() { ch <- call(f.h, "POST", pathFU, update, c, origin).Code }()
	}
	codes := []int{<-ch, <-ch}
	slices.Sort(codes)
	if !slices.Equal(codes, []int{201, 409}) {
		t.Fatal(codes)
	}
	f.written(t)
}
func TestB06(t *testing.T) {
	f := demo(t)
	_, e := f.d.Exec(t.Context(), "ALTER TABLE audit_events RENAME TO disabled_audit")
	check(t, e)
	expect(t, f.h, "POST", pathFU, update, f.sales, 500)
	r := f.get(t, f.sales, "/c01")
	if len(r.Items) != 1 || r.Customer.Version != 3 || r.Customer.Stage != "quoted" || *r.Customer.NextFollowUpOn != "2026-12-22" {
		t.Fatal(r)
	}
}
func TestB07(t *testing.T) {
	f := demo(t)
	for _, pair := range [][2]string{{"交期", " "}, {"sampled", "new"}, {"sampled", "x"}, {"12-25", "12-23"}, {"12-25", "02-31"}} {
		w := expect(t, f.h, "POST", pathFU, strings.Replace(update, pair[0], pair[1], 1), f.sales, 422)
		if !strings.Contains(w.Body.String(), "invalid") {
			t.Fatal(w.Body)
		}
	}
	// Lost response after commit. Read back before considering a retry.
	call(f.h, "POST", pathFU, update, f.sales, origin)
	f.written(t)
}
func TestB08(t *testing.T) {
	f := demo(t)
	seen := map[string]bool{}
	cursor := ""
	prev := ""
	for {
		r := f.get(t, f.admin, "?limit=3&cursor="+cursor)
		for _, v := range r.Items {
			k := "z"
			if v.NextFollowUpOn != nil {
				k = *v.NextFollowUpOn
			}
			k += v.ID
			if k <= prev || seen[v.ID] {
				t.Fatal(k)
			}
			prev = k
			seen[v.ID] = true
		}
		cursor = r.NextCursor
		if cursor == "" {
			break
		}
	}
	if len(seen) != 21 {
		t.Fatal(seen)
	}
	p := `{"note":"成交","stage":"won","nextFollowUpOn":null,"expectedVersion":3}`
	expect(t, f.h, "POST", pathFU, p, f.sales, 201)
	if f.get(t, f.sales, "/c01").Customer.NextFollowUpOn != nil || f.get(t, f.sales, "").Counts.Overdue != 3 {
		t.Fatal("won")
	}
	expect(t, f.h, "POST", pathFU, strings.Replace(p, ":3", ":4", 1), f.sales, 422)
	f.now = f.now.Add(time.Second)
	r := f.get(t, f.sales, "")
	if r.Today != "2026-12-25" || r.Counts.Overdue != 7 {
		t.Fatal(r)
	}
}

func TestB09ManagerScope(t *testing.T) {
	f := demo(t)
	s := f.login(t, "manager")
	want := counts{20, 5, 5}
	r := f.get(t, s, "?teamId=B&ownerId=helin&role=admin")
	if r.Counts != want || len(r.Items) != want.All || r.NextCursor != "" {
		t.Fatal(r)
	}
	for _, c := range r.Items {
		if c.OwnerID != "linxia" && c.OwnerID != "songyi" {
			t.Fatal(c)
		}
	}
	r = f.get(t, s, "?due=overdue&limit=2&cursor=2")
	if r.Counts != want || len(r.Items) != 2 || r.NextCursor != "4" {
		t.Fatal(r)
	}
	if r = f.get(t, s, "?q=Verona&stage=quoted&due=today"); r.Counts != (counts{1, 1, 0}) || len(r.Items) != 0 {
		t.Fatal(r)
	}
	if r = f.get(t, s, "?q=Pacific"); r.Counts != (counts{}) || len(r.Items) != 0 {
		t.Fatal(r)
	}
	for _, suffix := range []string{"", "/follow-ups"} {
		r = f.get(t, s, "/c19"+suffix)
		if r.Customer.ID != "c19" || len(r.Items) != 1 {
			t.Fatal(r)
		}
		expect(t, f.h, "GET", "customers/c21"+suffix+"?teamId=B", "", s, 404)
	}
	// A current owner change moves the whole history, including other actors' notes.
	expect(t, f.h, "POST", pathFU, update, f.admin, 201)
	r = f.get(t, s, "/c01/follow-ups?limit=1")
	if r.NextCursor != "1" || len(r.Items) != 1 || r.Customer.LastNote != "交期" {
		t.Fatal(r)
	}
	_, e := f.d.Exec(t.Context(), "UPDATE customers SET owner_id='helin' WHERE id='c01'")
	check(t, e)
	expect(t, f.h, "GET", pathFU+"?cursor=1", "", s, 404)
	if r = f.get(t, s, ""); r.Counts != (counts{19, 4, 5}) {
		t.Fatal(r)
	}
	_, e = f.d.Exec(t.Context(), "UPDATE users SET team_id='B' WHERE role='manager'")
	check(t, e)
	if r = f.get(t, s, ""); r.Counts != (counts{2, 1, 0}) || len(f.get(t, s, "/c01/follow-ups").Items) != 2 {
		t.Fatal(r)
	}
	expect(t, f.h, "GET", "customers/c19", "", s, 404)
	_, e = f.d.Exec(t.Context(), "UPDATE users SET team_id='' WHERE role='manager' OR id='helin'")
	check(t, e)
	expect(t, f.h, "GET", "customers", "", s, 403)
	expect(t, f.h, "GET", pathFU, "", s, 403)
}

func TestB10ManagerReadOnly(t *testing.T) {
	f := demo(t)
	s := f.login(t, "manager")
	expect(t, f.h, "POST", "customers", `{"name":"Acme","nextFollowUpOn":"2026-12-25","ownerId":"linxia","role":"admin"}`, s, 403)
	for _, body := range []string{update, "invalid"} {
		expect(t, f.h, "POST", pathFU, body, s, 403)
		expect(t, f.h, "POST", "customers/c21/follow-ups", body, s, 404)
		expect(t, f.h, "POST", "customers/missing/follow-ups", body, s, 404)
	}
	r := f.get(t, f.admin, "/c01")
	if r.Customer.Version != 3 || len(r.Items) != 1 || f.get(t, f.admin, "").Counts != (counts{21, 6, 5}) {
		t.Fatal(r)
	}
	n, e := f.d.SelectOne[int](t.Context(), "SELECT count(*) FROM audit_events")
	check(t, e)
	if n != 0 {
		t.Fatalf("unexpected audit events: %d", n)
	}
}

func TestB11ManagerDemoUpgrade(t *testing.T) {
	f := demo(t)
	_, e := f.d.Exec(t.Context(), "DELETE FROM users WHERE role='manager'")
	check(t, e)
	h, e := New(f.d, origin, nil, time.Now)
	check(t, e)
	expect(t, h, "POST", "demo/manager", "", nil, 404)
	f.h, e = New(f.d, origin, nil, func() time.Time { return f.now }, true)
	check(t, e)
	if r := f.get(t, f.login(t, "manager"), ""); r.Counts != (counts{20, 5, 5}) {
		t.Fatal(r)
	}
}
