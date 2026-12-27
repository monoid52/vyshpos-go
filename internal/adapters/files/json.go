package files

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/monoid52/vyshpos-go/internal/domain"
)

type JSON struct{ Path string }

type snapshot struct {
	Students    []student    `json:"students"`
	Criteria    []criterion  `json:"criteria"`
	Evaluations []evaluation `json:"evaluations"`
}

type student struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type criterion struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	MaxScore float64 `json:"max_score"`
	Weight   float64 `json:"weight"`
}

type evaluation struct {
	StudentID   string   `json:"student_id"`
	CriterionID string   `json:"criterion_id"`
	Score       *float64 `json:"score"` // distinguish missing from zero
	Comment     string   `json:"comment,omitempty"`
}

func (repo JSON) Save(b *domain.Gradebook) error {
	doc := snapshot{Students: []student{}, Criteria: []criterion{}, Evaluations: []evaluation{}}
	for _, s := range b.Students() {
		doc.Students = append(doc.Students, student{s.ID, s.Name})
	}
	for _, c := range b.Criteria() {
		doc.Criteria = append(doc.Criteria, criterion{c.ID, c.Name, c.MaxScore, c.Weight})
	}
	for _, e := range b.Evaluations() {
		score := e.Score()
		doc.Evaluations = append(doc.Evaluations, evaluation{e.StudentID(), e.CriterionID(), &score, e.Comment()})
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return replace(repo.Path, append(data, '\n'))
}

func (repo JSON) Load() (*domain.Gradebook, error) {
	data, err := os.ReadFile(repo.Path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.NewGradebook(), nil
	}
	if err != nil {
		return nil, err
	}
	book, err := restore(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", repo.Path, err)
	}
	return book, nil
}

func restore(data []byte) (*domain.Gradebook, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var doc snapshot
	if err := decoder.Decode(&doc); err != nil {
		return nil, fmt.Errorf("некорректный JSON: %w", err)
	}
	if decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("лишние данные после журнала")
	}
	if doc.Students == nil || doc.Criteria == nil || doc.Evaluations == nil {
		return nil, errors.New("ожидаются массивы students, criteria и evaluations")
	}
	// Reuse the same invariants as interactive entry, including uniqueness.
	b := domain.NewGradebook()
	for i, s := range doc.Students {
		if err := b.AddStudent(domain.Student{ID: s.ID, Name: s.Name}); err != nil {
			return nil, fmt.Errorf("students[%d]: %w", i, err)
		}
	}
	for i, c := range doc.Criteria {
		if err := b.AddCriterion(domain.Criterion{ID: c.ID, Name: c.Name, MaxScore: c.MaxScore, Weight: c.Weight}); err != nil {
			return nil, fmt.Errorf("criteria[%d]: %w", i, err)
		}
	}
	for i, e := range doc.Evaluations {
		if e.Score == nil {
			return nil, fmt.Errorf("evaluations[%d]: нет балла", i)
		}
		if err := b.Record(e.StudentID, e.CriterionID, *e.Score, e.Comment); err != nil {
			return nil, fmt.Errorf("evaluations[%d]: %w", i, err)
		}
	}
	return b, nil
}
