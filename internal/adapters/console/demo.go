package console

import (
	"errors"
	"fmt"

	"github.com/monoid52/vyshpos-go/internal/domain"
)

func (c *Console) Demo() error {
	fmt.Fprintln(c.out, "ПОС · Демонстрация на отдельном журнале")
	for _, s := range []domain.Student{
		{ID: "101", Name: "Анна Белова"},
		{ID: "102", Name: "Илья Серов"},
	} {
		if err := c.journal.AddStudent(s); err != nil {
			return err
		}
	}
	c.students()
	for _, item := range []domain.Criterion{
		{ID: "дз", Name: "Домашняя работа", MaxScore: 20, Weight: 0.6},
		{ID: "экз", Name: "Экзамен", MaxScore: 10, Weight: 0.4},
	} {
		if err := c.journal.AddCriterion(item); err != nil {
			return err
		}
	}
	c.criteria()
	if err := c.journal.Record("101", "экз", 12, ""); err == nil {
		return errors.New("принят балл выше максимума")
	} else {
		fmt.Fprintln(c.out, "\nПопытка поставить 12 из 10 отклонена:", err)
	}
	if err := c.journal.Record("101", "дз", 14, ""); err != nil {
		return err
	}
	if err := c.journal.Correct("101", "дз", 16, "Учтена вторая часть"); err != nil {
		return err
	}
	fmt.Fprintln(c.out, "Оценка Анны за домашнюю работу исправлена с 14 на 16.")
	if err := c.journal.Record("101", "экз", 9, ""); err != nil {
		return err
	}
	if err := c.journal.Record("102", "дз", 10, ""); err != nil {
		return err
	}
	c.evaluations()
	c.report()
	return c.export()
}
