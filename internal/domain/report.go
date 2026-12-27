package domain

import "math"

// Strategy returns the weight of a criterion in a particular calculation.
// Presence is separate from the score: an explicit zero counts in both modes.
type Strategy func(criterion Criterion, graded bool) float64

func GradedOnly(c Criterion, graded bool) float64 {
	if !graded {
		return 0
	}
	return c.Weight
}

func AllCriteria(c Criterion, _ bool) float64 { return c.Weight }

type Grade struct {
	Value   float64
	Defined bool
}

// Rounded is the published grade. Group averages use the original Value.
func (g Grade) Rounded() float64 { return math.Round(g.Value*100) / 100 }

type Result struct {
	Student        Student
	Graded         int
	Current, Final Grade
}

type Report struct {
	Rows      []Result
	Criteria  int
	MeanFinal Grade
}

// Summarize calculates a fresh report from one snapshot of the gradebook.
func Summarize(b *Gradebook) Report {
	criteria := b.Criteria()
	report := Report{Criteria: len(criteria)}
	var sum float64
	for _, s := range b.Students() {
		current, graded := calculate(b, s.ID, criteria, GradedOnly)
		final, _ := calculate(b, s.ID, criteria, AllCriteria)
		report.Rows = append(report.Rows, Result{s, graded, current, final})
		sum += final.Value
	}
	if len(report.Rows) > 0 && len(criteria) > 0 {
		report.MeanFinal = Grade{Value: sum / float64(len(report.Rows)), Defined: true}
	}
	return report
}

func calculate(b *Gradebook, student string, criteria []Criterion, strategy Strategy) (Grade, int) {
	var earned, total float64
	var graded int
	for _, c := range criteria {
		e, ok := b.evaluations[pair{student, c.ID}]
		weight := strategy(c, ok)
		total += weight
		if ok {
			graded++
			earned += e.Score() / c.MaxScore * weight
		}
	}
	if total == 0 {
		return Grade{}, graded
	}
	return Grade{Value: 10 * (earned / total), Defined: true}, graded
}
