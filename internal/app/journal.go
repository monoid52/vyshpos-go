// Package app is the application facade and owns the outgoing ports.
package app

import (
	"fmt"

	"github.com/monoid52/vyshpos-go/internal/domain"
)

type Repository interface {
	Load() (*domain.Gradebook, error)
	Save(*domain.Gradebook) error
}

type Exporter interface {
	Export(domain.Report) error
}

type Journal struct {
	repo     Repository
	exporter Exporter
	book     *domain.Gradebook
}

func Open(repo Repository, exporter Exporter) (*Journal, error) {
	book, err := repo.Load()
	if err != nil {
		return nil, fmt.Errorf("открытие журнала: %w", err)
	}
	return &Journal{repo: repo, exporter: exporter, book: book}, nil
}

// A failed save must leave the visible journal unchanged.
func (j *Journal) update(change func(*domain.Gradebook) error) error {
	next := j.book.Clone()
	if err := change(next); err != nil {
		return err
	}
	if err := j.repo.Save(next); err != nil {
		return fmt.Errorf("изменения не сохранены: %w", err)
	}
	j.book = next
	return nil
}

func (j *Journal) Students() []domain.Student       { return j.book.Students() }
func (j *Journal) Criteria() []domain.Criterion     { return j.book.Criteria() }
func (j *Journal) Evaluations() []domain.Evaluation { return j.book.Evaluations() }
func (j *Journal) Report() domain.Report            { return domain.Summarize(j.book) }
func (j *Journal) Export() error                    { return j.exporter.Export(j.Report()) }

func (j *Journal) AddStudent(s domain.Student) error {
	return j.update(func(b *domain.Gradebook) error { return b.AddStudent(s) })
}

func (j *Journal) RenameStudent(id, name string) error {
	return j.update(func(b *domain.Gradebook) error { return b.RenameStudent(id, name) })
}

func (j *Journal) RemoveStudent(id string) error {
	return j.update(func(b *domain.Gradebook) error { return b.RemoveStudent(id) })
}

func (j *Journal) AddCriterion(c domain.Criterion) error {
	return j.update(func(b *domain.Gradebook) error { return b.AddCriterion(c) })
}

func (j *Journal) ChangeCriterion(c domain.Criterion) error {
	return j.update(func(b *domain.Gradebook) error { return b.ChangeCriterion(c) })
}

func (j *Journal) RemoveCriterion(id string) error {
	return j.update(func(b *domain.Gradebook) error { return b.RemoveCriterion(id) })
}

func (j *Journal) Record(student, criterion string, score float64, comment string) error {
	return j.update(func(b *domain.Gradebook) error { return b.Record(student, criterion, score, comment) })
}

func (j *Journal) Correct(student, criterion string, score float64, comment string) error {
	return j.update(func(b *domain.Gradebook) error { return b.Correct(student, criterion, score, comment) })
}

func (j *Journal) Revoke(student, criterion string) error {
	return j.update(func(b *domain.Gradebook) error { return b.Revoke(student, criterion) })
}
