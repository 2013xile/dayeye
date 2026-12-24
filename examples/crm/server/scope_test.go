package server

import "testing"

// A cached session must not preserve stale team access or bypass a revocation.
func TestD01ScopeChange(t *testing.T) {
	f := demo(t)
	c := f.login(t, "manager")
	assertCounts := func(want counts) {
		t.Helper()
		if got := f.get(t, c, "?due=overdue&limit=1").Counts; got != want {
			t.Fatalf("scope: %+v want %+v", got, want)
		}
	}
	assertCounts(counts{20, 5, 5})
	if f.get(t, c, "?q=Pacific").Counts != (counts{}) {
		t.Fatal("cross-team search")
	}
	for _, path := range []string{"customers/c01", "customers/c19/follow-ups"} {
		expect(t, f.h, "GET", path, "", c, 200)
	}
	expect(t, f.h, "POST", "customers/c19/follow-ups", update, c, 403)
	expect(t, f.h, "POST", "customers/c21/follow-ups", update, c, 404)
	_, err := f.d.Exec(t.Context(), "UPDATE users SET team_id=? WHERE role=?", "B", "manager")
	check(t, err)
	assertCounts(counts{1, 1, 0})
	expect(t, f.h, "GET", "customers/c01/follow-ups", "", c, 404)
	expect(t, f.h, "GET", "customers/c21/follow-ups", "", c, 200)
	_, err = f.d.Exec(t.Context(), "UPDATE users SET role=? WHERE role=?", "guest", "manager")
	check(t, err)
	expect(t, f.h, "GET", "customers", "", c, 403)
	if f.get(t, f.sales, "").Counts != (counts{18, 4, 4}) {
		t.Fatal("sales scope changed")
	}
}
