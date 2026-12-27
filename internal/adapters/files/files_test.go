package files_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/monoid52/vyshpos-go/internal/adapters/files"
	"github.com/monoid52/vyshpos-go/internal/domain"
)

func TestJSONRoundTrip(t *testing.T) {
	repo := files.JSON{Path: filepath.Join(t.TempDir(), "journal.json")}
	b, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []error{
		b.AddStudent(domain.Student{ID: "с2", Name: "Ева"}),
		b.AddStudent(domain.Student{ID: "с1", Name: "Иван"}),
		b.AddCriterion(domain.Criterion{ID: "дз", Name: "ДЗ", MaxScore: 15, Weight: 0.3}),
		b.Record("с2", "дз", 12.5, `Задание "Б"`),
		b.Record("с1", "дз", 0, ""),
	} {
		if step != nil {
			t.Fatal(step)
		}
	}
	if err := repo.Save(b); err != nil {
		t.Fatal(err)
	}
	restored, err := repo.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(b.Students(), restored.Students()) ||
		!reflect.DeepEqual(b.Criteria(), restored.Criteria()) ||
		!reflect.DeepEqual(b.Evaluations(), restored.Evaluations()) {
		t.Fatal("data changed after saving and loading")
	}
}

func TestLoadRejectsInvalidSnapshots(t *testing.T) {
	repo := files.JSON{Path: filepath.Join(t.TempDir(), "journal.json")}
	const prefix = `{"students":[{"id":"s","name":"Аня"}],"criteria":[{"id":"d","name":"ДЗ","max_score":10,"weight":1}],"evaluations":[`
	const entry = `{"student_id":"s","criterion_id":"d","score":0}`
	for _, text := range []string{
		"", `{}`, prefix, prefix + `]} {}`,
		prefix + `{"student_id":"s","criterion_id":"d"}]}`,
		prefix + `{"student_id":"s","criterion_id":"d","score":null}]}`,
		prefix + `{"student_id":"s","criterion_id":"x","score":1}]}`,
		prefix + `{"student_id":"s","criterion_id":"d","score":12}]}`,
		prefix + entry + `,` + entry + `]}`,
	} {
		if err := os.WriteFile(repo.Path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Load(); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}

func TestCSVQuotesNamesAndDistinguishesZero(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.csv")
	dest := files.CSV{Path: path}
	r := domain.Report{Criteria: 2, Rows: []domain.Result{
		{Student: domain.Student{ID: "a", Name: `Аня; "А"`}, Final: domain.Grade{Defined: true}},
		{Student: domain.Student{ID: "b", Name: "=1+2"}, Graded: 1,
			Current: domain.Grade{Defined: true, Value: 8.625}, Final: domain.Grade{Defined: true, Value: 5.175}},
	}}
	if err := dest.Export(r); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(data), "a;\"Аня; \"\"А\"\"\";0;2;;0,00\nb;'=1+2;1;2;8,63;5,18\n") {
		t.Fatalf("unexpected CSV:\n%s", data)
	}
}
