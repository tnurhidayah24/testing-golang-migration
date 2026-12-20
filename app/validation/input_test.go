package validation

import "testing"

func TestListLimits(t *testing.T) {
	valid := List{Page: 1, Limit: 100, Sort: "created_at", Order: "DESC"}
	if valid.Validate() != nil {
		t.Fatal("valid request rejected")
	}
	for _, change := range []func(*List){
		func(q *List) { q.Page = 0 }, func(q *List) { q.Limit = 101 }, func(q *List) { q.Sort = "unknown" }, func(q *List) { q.Order = "random" }, func(q *List) { q.TypeID = -1 },
	} {
		q := valid
		change(&q)
		if q.Validate() == nil {
			t.Errorf("accepted %+v", q)
		}
	}
}
func TestEmail(t *testing.T) {
	email, err := Email("  USER@example.com ")
	if email != "user@example.com" || err != nil {
		t.Fatal("email normalization")
	}
	if _, err := Email("not-an-email"); err == nil {
		t.Fatal("invalid email accepted")
	}
}
