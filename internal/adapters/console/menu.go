// Package console is the input adapter for the journal.
package console

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/monoid52/vyshpos-go/internal/app"
	"github.com/monoid52/vyshpos-go/internal/domain"
)

type Console struct {
	in      *bufio.Scanner
	out     io.Writer
	journal *app.Journal
	csvPath string
}

func New(j *app.Journal, in io.Reader, out io.Writer, csvPath string) *Console {
	return &Console{bufio.NewScanner(in), out, j, csvPath}
}

func (c *Console) ask(prompt string) (string, error) {
	fmt.Fprint(c.out, prompt)
	if !c.in.Scan() {
		return "", io.EOF
	}
	return strings.TrimSpace(c.in.Text()), nil
}

func (c *Console) number(prompt string) (float64, error) {
	raw, err := c.ask(prompt)
	if err != nil {
		return 0, err
	}
	value, err := strconv.ParseFloat(strings.ReplaceAll(raw, ",", "."), 64)
	if err != nil {
		return 0, fmt.Errorf("ожидалось число, получено %q", raw)
	}
	return value, nil
}

func (c *Console) Run() error {
	fmt.Fprintln(c.out, "ПОС · Преподавательская оценка студентов")
	fmt.Fprintln(c.out, "Изменения сохраняются автоматически. Для выбора введите номер пункта.")
	const main = "1 Студенты   2 Критерии   3 Оценки   4 Итоги   5 Экспорт CSV   0 Выход"
	err := c.menu(main, nil, c.selectSection)
	if err == io.EOF {
		return c.in.Err()
	}
	return err
}

func (c *Console) menu(options string, list func(), action func(string) error) error {
	for {
		if list != nil {
			list()
		}
		cmd, err := c.ask("\n" + options + "\n> ")
		if err != nil || cmd == "0" {
			return err
		}
		if list != nil && cmd != "1" && cmd != "2" && cmd != "3" {
			fmt.Fprintln(c.out, "Выберите пункт от 0 до 3.")
			continue
		}
		if err := action(cmd); err == io.EOF {
			return err
		} else if err != nil {
			fmt.Fprintln(c.out, "Ошибка:", err)
		} else if list != nil {
			fmt.Fprintln(c.out, "Сохранено.")
		}
	}
}

func (c *Console) selectSection(choice string) error {
	const edit = "1 Добавить   2 Изменить   3 Удалить   0 Назад"
	switch choice {
	case "1":
		return c.menu(edit, c.students, c.student)
	case "2":
		return c.menu(edit, c.criteria, c.criterion)
	case "3":
		if len(c.journal.Students()) == 0 || len(c.journal.Criteria()) == 0 {
			return errors.New("сначала добавьте студента и критерий")
		}
		c.students()
		c.criteria()
		return c.menu("1 Выставить   2 Исправить   3 Отменить   0 Назад", c.evaluations, c.evaluation)
	case "4":
		c.report()
		return nil
	case "5":
		return c.export()
	default:
		return errors.New("выберите пункт от 0 до 5")
	}
}

func (c *Console) student(action string) error {
	id, err := c.ask("ID студента (например, 101): ")
	if err != nil {
		return err
	}
	if action == "3" {
		return c.journal.RemoveStudent(id)
	}
	name, err := c.ask("Имя: ")
	if err != nil {
		return err
	}
	if action == "2" {
		return c.journal.RenameStudent(id, name)
	}
	return c.journal.AddStudent(domain.Student{ID: id, Name: name})
}

func (c *Console) criterion(action string) error {
	id, err := c.ask("ID критерия (например, дз1): ")
	if err != nil {
		return err
	}
	if action == "3" {
		return c.journal.RemoveCriterion(id)
	}
	name, err := c.ask("Название: ")
	if err != nil {
		return err
	}
	maxScore, err := c.number("Максимальный балл: ")
	if err != nil {
		return err
	}
	weight, err := c.number("Относительный вес (например, 0,3): ")
	if err != nil {
		return err
	}
	criterion := domain.Criterion{ID: id, Name: name, MaxScore: maxScore, Weight: weight}
	if action == "2" {
		return c.journal.ChangeCriterion(criterion)
	}
	return c.journal.AddCriterion(criterion)
}

func (c *Console) evaluation(action string) error {
	student, err := c.ask("ID студента: ")
	if err != nil {
		return err
	}
	criterion, err := c.ask("ID критерия: ")
	if err != nil {
		return err
	}
	if action == "3" {
		return c.journal.Revoke(student, criterion)
	}
	score, err := c.number("Балл: ")
	if err != nil {
		return err
	}
	comment, err := c.ask("Комментарий (Enter — без комментария): ")
	if err != nil {
		return err
	}
	if action == "2" {
		return c.journal.Correct(student, criterion, score, comment)
	}
	return c.journal.Record(student, criterion, score, comment)
}

func (c *Console) export() error {
	if err := c.journal.Export(); err != nil {
		return fmt.Errorf("экспорт: %w", err)
	}
	fmt.Fprintln(c.out, "Итоги выгружены в", c.csvPath)
	return nil
}
