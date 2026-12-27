package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func execute(t *testing.T, input string, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := run(args, strings.NewReader(input), &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	return out.String()
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestMenuPersistsCorrectsAndRevokes(t *testing.T) {
	dir := t.TempDir()
	data, csv := filepath.Join(dir, "course.json"), filepath.Join(dir, "grades.csv")
	args := []string{"-data", data, "-csv", csv}
	out := execute(t, strings.Join([]string{
		"1", "1", "s", "Анна", "2", "s", "Анна Белова", "0",
		"2", "1", "hw", "ДЗ", "20", "0,6", "1", "exam", "Тест", "10", "0.4", "0",
		"3", "1", "s", "hw", "21", "", "1", "s", "hw", "14,5", "первый балл", "0", "0",
	}, "\n"), args...)
	if !strings.Contains(out, "допустим балл от 0 до 20") {
		t.Fatal(out)
	}
	out = execute(t, "3\n2\ns\nhw\n16\nисправлено\n0\n4\n5\n0\n", args...)
	if !strings.Contains(out, "первый балл") || !strings.Contains(out, "4.80") ||
		!strings.Contains(read(t, csv), "s;Анна Белова;1;2;8,00;4,80") {
		t.Fatal(out)
	}
	execute(t, "3\n3\ns\nhw\n0\n5\n0", args...)
	if !strings.Contains(read(t, csv), "s;Анна Белова;0;2;;0,00") {
		t.Fatal("revocation missing from updated export")
	}
	out = execute(t, "2\n2\nhw\nПроект\n10\n1\n3\nhw\n0\n1\n3\ns\n0\n4\n0", args...)
	if !strings.Contains(out, "Проект") || !strings.Contains(out, "добавьте студентов") {
		t.Fatal(out)
	}
}

func TestDemoDoesNotChangeJournal(t *testing.T) {
	dir := t.TempDir()
	data, csv := filepath.Join(dir, "existing.json"), filepath.Join(dir, "demo.csv")
	if err := os.WriteFile(data, []byte("не трогать"), 0600); err != nil {
		t.Fatal(err)
	}
	out := execute(t, "", "-demo", "-data", data, "-csv", csv)
	if read(t, data) != "не трогать" || !strings.Contains(out, "5.70") ||
		!strings.Contains(read(t, csv), "101;Анна Белова;2;2;8,40;8,40\n102;Илья Серов;1;2;5,00;3,00") {
		t.Fatal(out)
	}
	if err := run([]string{"-data", data}, strings.NewReader("0"), io.Discard); err == nil ||
		!strings.Contains(err.Error(), "некорректный JSON") {
		t.Fatalf("expected a readable error opening broken journal: %v", err)
	}
}

func TestInterruptedInputAndOverlappingPaths(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.json")
	execute(t, "1\n1\ns\n", "-data", path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("unfinished form wrote a file")
	}
	if err := run([]string{"-data", path, "-csv", path}, strings.NewReader("5"), io.Discard); err == nil {
		t.Fatal("export could overwrite the journal")
	}
}
