package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/monoid52/vyshpos-go/internal/adapters/console"
	"github.com/monoid52/vyshpos-go/internal/adapters/files"
	"github.com/monoid52/vyshpos-go/internal/app"
	"go.uber.org/dig"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer) error {
	flags := flag.NewFlagSet("vyshpos", flag.ContinueOnError)
	flags.SetOutput(out)
	data := flags.String("data", "journal.json", "файл журнала")
	csv := flags.String("csv", "", "файл экспорта (results.csv, в демо — demo.csv)")
	demo := flags.Bool("demo", false, "пройти сценарий на временном журнале и выгрузить итоги")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("ожидались только флаги, см. -help")
	}
	if *csv == "" {
		*csv = "results.csv"
		if *demo {
			*csv = "demo.csv"
		}
	}
	if err := checkPaths(*data, *csv); err != nil {
		return err
	}
	if *demo {
		dir, err := os.MkdirTemp("", "vyshpos-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		*data = filepath.Join(dir, "journal.json")
	}

	container := dig.New()
	for _, provider := range []any{
		func() app.Repository { return files.JSON{Path: *data} },
		func() app.Exporter { return files.CSV{Path: *csv} },
		app.Open,
		func(j *app.Journal) *console.Console { return console.New(j, in, out, *csv) },
	} {
		if err := container.Provide(provider); err != nil {
			return err
		}
	}
	err := container.Invoke(func(ui *console.Console) error {
		if *demo {
			return ui.Demo()
		}
		return ui.Run()
	})
	return dig.RootCause(err)
}

func checkPaths(data, csv string) error {
	a, err := filepath.Abs(data)
	if err != nil {
		return err
	}
	b, err := filepath.Abs(csv)
	if err != nil {
		return err
	}
	infoA, _ := os.Stat(a)
	infoB, _ := os.Stat(b)
	if a == b || (infoA != nil && infoB != nil && os.SameFile(infoA, infoB)) {
		return errors.New("для журнала и экспорта нужны разные файлы")
	}
	return nil
}
