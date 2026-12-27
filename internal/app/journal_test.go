package app_test

import (
	"errors"
	"testing"

	"github.com/monoid52/vyshpos-go/internal/app"
	"github.com/monoid52/vyshpos-go/internal/domain"
)

type store struct {
	saveErr error
	saves   int
}

func (*store) Load() (*domain.Gradebook, error) { return domain.NewGradebook(), nil }
func (s *store) Save(*domain.Gradebook) error {
	s.saves++
	return s.saveErr
}

type capture struct{ report domain.Report }

func (c *capture) Export(r domain.Report) error {
	c.report = r
	return nil
}

func TestJournalPublishesOnlySavedChanges(t *testing.T) {
	repo, dest := &store{}, &capture{}
	j, err := app.Open(repo, dest)
	if err != nil {
		t.Fatal(err)
	}
	s := domain.Student{ID: "1", Name: "Анна"}
	if err := j.AddStudent(s); err != nil {
		t.Fatal(err)
	}
	if err := j.AddStudent(s); err == nil || repo.saves != 1 {
		t.Fatal("invalid change reached the repository")
	}
	repo.saveErr = errors.New("disk full")
	if err := j.RenameStudent(s.ID, "Мария"); !errors.Is(err, repo.saveErr) {
		t.Fatalf("missing save error: %v", err)
	}
	j.Students()[0].Name = "changed outside"
	if err := j.Export(); err != nil {
		t.Fatal(err)
	}
	if j.Students()[0] != s || dest.report.Rows[0].Student != s {
		t.Fatal("unsaved change visible in journal or exported report")
	}
}
