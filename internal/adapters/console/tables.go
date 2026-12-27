package console

import (
	"fmt"
	"text/tabwriter"

	"github.com/monoid52/vyshpos-go/internal/domain"
)

func (c *Console) table(title, header string) *tabwriter.Writer {
	fmt.Fprintln(c.out, "\n"+title)
	w := tabwriter.NewWriter(c.out, 0, 4, 3, ' ', 0)
	fmt.Fprintln(w, header)
	return w
}

func (c *Console) students() {
	students := c.journal.Students()
	if len(students) == 0 {
		fmt.Fprintln(c.out, "\nСтудентов пока нет.")
		return
	}
	w := c.table("Студенты", "ID\tИмя")
	for _, s := range students {
		fmt.Fprintf(w, "%s\t%s\n", s.ID, s.Name)
	}
	w.Flush()
}

func (c *Console) criteria() {
	criteria := c.journal.Criteria()
	if len(criteria) == 0 {
		fmt.Fprintln(c.out, "\nКритериев пока нет.")
		return
	}
	w := c.table("Критерии", "ID\tНазвание\tМаксимум\tВес")
	for _, item := range criteria {
		fmt.Fprintf(w, "%s\t%s\t%g\t%g\n", item.ID, item.Name, item.MaxScore, item.Weight)
	}
	w.Flush()
}

func (c *Console) evaluations() {
	evaluations := c.journal.Evaluations()
	if len(evaluations) == 0 {
		fmt.Fprintln(c.out, "\nОценок пока нет.")
		return
	}
	w := c.table("Оценки", "ID студента\tКритерий\tБалл\tКомментарий")
	for _, e := range evaluations {
		fmt.Fprintf(w, "%s\t%s\t%g\t%s\n", e.StudentID(), e.CriterionID(), e.Score(), e.Comment())
	}
	w.Flush()
}

func grade(g domain.Grade) string {
	if !g.Defined {
		return "—"
	}
	return fmt.Sprintf("%.2f", g.Rounded())
}

func (c *Console) report() {
	r := c.journal.Report()
	if len(r.Rows) == 0 {
		fmt.Fprintln(c.out, "\nДля расчёта добавьте студентов.")
		return
	}
	w := c.table("Итоги из 10", "ID\tСтудент\tВыставлено\tТекущий\tИтог")
	for _, row := range r.Rows {
		fmt.Fprintf(w, "%s\t%s\t%d/%d\t%s\t%s\n", row.Student.ID, row.Student.Name,
			row.Graded, r.Criteria, grade(row.Current), grade(row.Final))
	}
	w.Flush()
	fmt.Fprintln(c.out, "Средний итог по группе:", grade(r.MeanFinal))
	fmt.Fprintln(c.out, "Текущий балл учитывает только выставленные оценки. В итоге пропуски дают 0.")
}
