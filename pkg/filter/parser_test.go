package filter

import "testing"

type stubQuoter struct{ fn func(string) string }

func (s stubQuoter) QuoteIdent(name string) string { return s.fn(name) }

func TestBuildWhere_UsesQuoter(t *testing.T) {
	p := &Params{Criteria: []Criterion{{Field: "name", Operator: OpEq, Value: "x"}}}
	q := stubQuoter{fn: func(s string) string { return "`" + s + "`" }}
	clauses, args := p.BuildWhere(q)
	if len(clauses) != 1 || clauses[0] != "`name` = ?" {
		t.Fatalf("got %v", clauses)
	}
	if len(args) != 1 || args[0] != "x" {
		t.Fatalf("got %v", args)
	}
}

func TestSortClause_UsesQuoter(t *testing.T) {
	p := &Params{Sort: "-created_at"}
	q := stubQuoter{fn: func(s string) string { return "`" + s + "`" }}
	if got := p.SortClause(q); got != "`created_at` DESC" {
		t.Fatalf("got %q", got)
	}
}