package domain_test

import (
	"math"
	"testing"

	"github.com/monoid52/vyshpos-go/internal/domain"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func course(t *testing.T) *domain.Gradebook {
	t.Helper()
	b := domain.NewGradebook()
	must(t, b.AddStudent(domain.Student{ID: "s", Name: "Иван"}))
	must(t, b.AddCriterion(domain.Criterion{ID: "hw", Name: "ДЗ", MaxScore: 20, Weight: 3}))
	return b
}

func TestEvaluationRequiresKnownStudentAndCriterion(t *testing.T) {
	b := course(t)
	for _, args := range []struct {
		student, criterion string
		score              float64
	}{
		{"missing", "hw", 10},
		{"s", "missing", 10},
		{"s", "hw", -0.1},
		{"s", "hw", 20.1},
		{"s", "hw", math.NaN()},
		{"s", "hw", math.Inf(1)},
	} {
		if err := b.Record(args.student, args.criterion, args.score, ""); err == nil {
			t.Errorf("accepted %+v", args)
		}
	}
	if len(b.Evaluations()) != 0 {
		t.Fatal("invalid evaluation was stored")
	}
	must(t, b.Record("s", "hw", 0, ""))
	must(t, b.Correct("s", "hw", 20, "полный балл"))
	e := b.Evaluations()[0]
	if e.Score() != 20 || e.Comment() != "полный балл" {
		t.Fatalf("unexpected replacement: %+v", e)
	}
}

func TestChangesCannotInvalidateExistingGrades(t *testing.T) {
	b := course(t)
	must(t, b.Record("s", "hw", 15, "первая проверка"))
	before := b.Evaluations()[0]
	item := b.Criteria()[0]
	item.MaxScore = 14
	for name, err := range map[string]error{
		"duplicate":      b.Record("s", "hw", 10, ""),
		"invalid edit":   b.Correct("s", "hw", 21, ""),
		"lower maximum":  b.ChangeCriterion(item),
		"remove student": b.RemoveStudent("s"),
		"remove item":    b.RemoveCriterion("hw"),
	} {
		if err == nil {
			t.Errorf("%s unexpectedly succeeded", name)
		}
	}
	if b.Criteria()[0].MaxScore != 20 || b.Evaluations()[0] != before {
		t.Fatal("rejected operation changed the gradebook")
	}
	must(t, b.Revoke("s", "hw"))
	if b.Correct("s", "hw", 10, "") == nil || b.Revoke("s", "hw") == nil {
		t.Fatal("changed a missing grade")
	}
	must(t, b.RemoveCriterion("hw"))
	must(t, b.RemoveStudent("s"))
}

func TestEntityValidation(t *testing.T) {
	b := course(t)
	for _, s := range []domain.Student{
		{ID: "", Name: "Анна"}, {ID: "s", Name: "Дубликат"},
		{ID: "s 2", Name: "Анна"}, {ID: "s2", Name: " "},
	} {
		if b.AddStudent(s) == nil {
			t.Errorf("accepted %+v", s)
		}
	}
	for _, n := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		for _, item := range []domain.Criterion{
			{ID: "a", Name: "A", MaxScore: n, Weight: 1},
			{ID: "b", Name: "B", MaxScore: 10, Weight: n},
		} {
			if b.AddCriterion(item) == nil {
				t.Errorf("accepted %+v", item)
			}
		}
	}
	if b.AddCriterion(b.Criteria()[0]) == nil {
		t.Error("duplicate criterion")
	}
}

func TestResultsFollowCorrectionsRevocationAndRubric(t *testing.T) {
	b := course(t)
	must(t, b.AddCriterion(domain.Criterion{ID: "exam", Name: "Экзамен", MaxScore: 10, Weight: 2}))
	must(t, b.Record("s", "hw", 16, ""))
	check := func(count int, current, final float64) {
		t.Helper()
		row := domain.Summarize(b).Rows[0]
		if row.Graded != count || !row.Current.Defined || !row.Final.Defined ||
			math.Abs(row.Current.Value-current) > 1e-10 || math.Abs(row.Final.Value-final) > 1e-10 {
			t.Fatalf("got %+v, want %d grades, current %g, final %g", row, count, current, final)
		}
	}
	check(1, 8, 4.8)
	must(t, b.Record("s", "exam", 0, ""))
	check(2, 4.8, 4.8)
	must(t, b.Correct("s", "exam", 9, ""))
	check(2, 8.4, 8.4)
	must(t, b.ChangeCriterion(domain.Criterion{ID: "hw", Name: "Проект", MaxScore: 40, Weight: 2}))
	check(2, 6.5, 6.5)
	must(t, b.Revoke("s", "hw"))
	check(1, 9, 4.5)
}

func TestUndefinedGradesAndGroupMean(t *testing.T) {
	b := domain.NewGradebook()
	must(t, b.AddStudent(domain.Student{ID: "a", Name: "Аня"}))
	r := domain.Summarize(b)
	if r.MeanFinal.Defined || r.Rows[0].Current.Defined || r.Rows[0].Final.Defined {
		t.Fatal("empty rubric produced a numeric result")
	}
	must(t, b.AddStudent(domain.Student{ID: "b", Name: "Аня"}))
	must(t, b.AddCriterion(domain.Criterion{ID: "test", Name: "Тест", MaxScore: 5, Weight: 0.1}))
	must(t, b.Record("b", "test", 5, ""))
	r = domain.Summarize(b)
	if r.Rows[0].Current.Defined || r.Rows[0].Final != (domain.Grade{Defined: true}) ||
		r.MeanFinal != (domain.Grade{Defined: true, Value: 5}) {
		t.Fatalf("unexpected results for ungraded student: %+v", r)
	}
}
