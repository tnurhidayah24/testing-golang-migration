package pagination

import "testing"

func TestListAndResult(t *testing.T) {
	args := map[string]any{}
	for k, field := range Arguments(10) {
		args[k] = field.DefaultValue
	}
	q := List(args)
	if q.Validate() != nil || q.Page != 1 || q.Limit != 10 || q.Order != "ASC" || q.Sort != "id" {
		t.Fatalf("bad defaults: %+v", q)
	}
	for total, pages := range map[int64]int64{0: 0, 1: 1, 10: 1, 11: 2} {
		if got := Result(q, nil, total)["total_page"]; got != pages {
			t.Errorf("total %d: got %v", total, got)
		}
	}
	q.Sort = "custom_id"
	if q.Validate() == nil || q.Validate("custom_id") != nil {
		t.Fatal("module sort whitelist ignored")
	}
}
