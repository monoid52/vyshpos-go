// Package domain contains the rules of a single course.
package domain

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"unicode"
)

type Student struct {
	ID, Name string
}

type Criterion struct {
	ID, Name         string
	MaxScore, Weight float64
}

func (c Criterion) validate() error {
	if err := validateIdentity(c.ID, c.Name); err != nil {
		return err
	}
	if !(c.MaxScore > 0) || math.IsInf(c.MaxScore, 0) {
		return errors.New("максимальный балл должен быть положительным конечным числом")
	}
	if !(c.Weight > 0 && c.Weight <= 1_000_000) {
		return errors.New("вес должен быть больше 0 и не больше 1 000 000")
	}
	return nil
}

func (c Criterion) checkScore(score float64) error {
	if !(score >= 0 && score <= c.MaxScore) {
		return fmt.Errorf("по критерию %q допустим балл от 0 до %g", c.ID, c.MaxScore)
	}
	return nil
}

func validateIdentity(id, name string) error {
	if id == "" || strings.IndexFunc(id, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("-_.", r)
	}) >= 0 {
		return errors.New("укажите ID из букв, цифр, точек, дефисов или подчёркиваний")
	}
	if strings.TrimSpace(name) == "" || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return errors.New("имя или название должно быть непустым и занимать одну строку")
	}
	return nil
}

type pair struct{ student, criterion string }

// Evaluation is a value: a correction replaces it in full.
type Evaluation struct {
	key     pair
	score   float64
	comment string
}

func (e Evaluation) StudentID() string   { return e.key.student }
func (e Evaluation) CriterionID() string { return e.key.criterion }
func (e Evaluation) Score() float64      { return e.score }
func (e Evaluation) Comment() string     { return e.comment }

// Gradebook is the aggregate root. Only value copies leave the aggregate.
type Gradebook struct {
	students    map[string]Student
	criteria    map[string]Criterion
	evaluations map[pair]Evaluation
}

func NewGradebook() *Gradebook {
	return &Gradebook{
		students:    make(map[string]Student),
		criteria:    make(map[string]Criterion),
		evaluations: make(map[pair]Evaluation),
	}
}

func (b *Gradebook) Clone() *Gradebook {
	return &Gradebook{maps.Clone(b.students), maps.Clone(b.criteria), maps.Clone(b.evaluations)}
}

func byID[T any](items map[string]T) []T {
	values := make([]T, 0, len(items))
	for _, id := range slices.Sorted(maps.Keys(items)) {
		values = append(values, items[id])
	}
	return values
}

func (b *Gradebook) Students() []Student   { return byID(b.students) }
func (b *Gradebook) Criteria() []Criterion { return byID(b.criteria) }

func (b *Gradebook) Evaluations() []Evaluation {
	return slices.SortedFunc(maps.Values(b.evaluations), func(a, b Evaluation) int {
		if d := cmp.Compare(a.StudentID(), b.StudentID()); d != 0 {
			return d
		}
		return cmp.Compare(a.CriterionID(), b.CriterionID())
	})
}

func (b *Gradebook) AddStudent(s Student) error {
	if _, ok := b.students[s.ID]; ok {
		return fmt.Errorf("студент %q уже есть", s.ID)
	}
	if err := validateIdentity(s.ID, s.Name); err != nil {
		return err
	}
	b.students[s.ID] = s
	return nil
}

func (b *Gradebook) RenameStudent(id, name string) error {
	if _, ok := b.students[id]; !ok {
		return fmt.Errorf("нет студента %q", id)
	}
	if err := validateIdentity(id, name); err != nil {
		return err
	}
	b.students[id] = Student{ID: id, Name: name}
	return nil
}

func (b *Gradebook) RemoveStudent(id string) error {
	if _, ok := b.students[id]; !ok {
		return fmt.Errorf("нет студента %q", id)
	}
	for k := range b.evaluations {
		if k.student == id {
			return fmt.Errorf("сначала отмените оценки студента %q", id)
		}
	}
	delete(b.students, id)
	return nil
}

func (b *Gradebook) AddCriterion(c Criterion) error {
	if _, ok := b.criteria[c.ID]; ok {
		return fmt.Errorf("критерий %q уже есть", c.ID)
	}
	if err := c.validate(); err != nil {
		return err
	}
	b.criteria[c.ID] = c
	return nil
}

func (b *Gradebook) ChangeCriterion(c Criterion) error {
	if _, ok := b.criteria[c.ID]; !ok {
		return fmt.Errorf("нет критерия %q", c.ID)
	}
	if err := c.validate(); err != nil {
		return err
	}
	for k, e := range b.evaluations {
		if k.criterion == c.ID && e.Score() > c.MaxScore {
			return fmt.Errorf("у студента %q уже стоит %g, это больше нового максимума", k.student, e.Score())
		}
	}
	b.criteria[c.ID] = c
	return nil
}

func (b *Gradebook) RemoveCriterion(id string) error {
	if _, ok := b.criteria[id]; !ok {
		return fmt.Errorf("нет критерия %q", id)
	}
	for k := range b.evaluations {
		if k.criterion == id {
			return fmt.Errorf("сначала отмените оценки по критерию %q", id)
		}
	}
	delete(b.criteria, id)
	return nil
}

// newEvaluation is the factory for both original and corrected grades.
func (b *Gradebook) newEvaluation(key pair, score float64, comment string) (Evaluation, error) {
	if _, ok := b.students[key.student]; !ok {
		return Evaluation{}, fmt.Errorf("нет студента %q", key.student)
	}
	c, ok := b.criteria[key.criterion]
	if !ok {
		return Evaluation{}, fmt.Errorf("нет критерия %q", key.criterion)
	}
	if err := c.checkScore(score); err != nil {
		return Evaluation{}, err
	}
	if strings.IndexFunc(comment, unicode.IsControl) >= 0 {
		return Evaluation{}, errors.New("комментарий должен занимать одну строку")
	}
	return Evaluation{key, score, strings.TrimSpace(comment)}, nil
}

func (b *Gradebook) Record(student, criterion string, score float64, comment string) error {
	key := pair{student, criterion}
	if _, ok := b.evaluations[key]; ok {
		return errors.New("оценка уже выставлена, её можно исправить")
	}
	e, err := b.newEvaluation(key, score, comment)
	if err != nil {
		return err
	}
	b.evaluations[key] = e
	return nil
}

func (b *Gradebook) Correct(student, criterion string, score float64, comment string) error {
	key := pair{student, criterion}
	if _, ok := b.evaluations[key]; !ok {
		return errors.New("нет оценки для исправления")
	}
	e, err := b.newEvaluation(key, score, comment)
	if err != nil {
		return err
	}
	b.evaluations[key] = e
	return nil
}

func (b *Gradebook) Revoke(student, criterion string) error {
	key := pair{student, criterion}
	if _, ok := b.evaluations[key]; !ok {
		return errors.New("нет оценки для отмены")
	}
	delete(b.evaluations, key)
	return nil
}
