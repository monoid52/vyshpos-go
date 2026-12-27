package files

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"

	"github.com/monoid52/vyshpos-go/internal/domain"
)

type CSV struct{ Path string }

func (dest CSV) Export(report domain.Report) error {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Comma = ';'
	if err := writer.Write([]string{"ID", "Студент", "Выставлено", "Критериев", "Текущий", "Итог"}); err != nil {
		return err
	}
	for _, row := range report.Rows {
		if err := writer.Write([]string{
			textCell(row.Student.ID), textCell(row.Student.Name),
			strconv.Itoa(row.Graded), strconv.Itoa(report.Criteria),
			decimal(row.Current), decimal(row.Final),
		}); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return replace(dest.Path, buf.Bytes())
}

func decimal(g domain.Grade) string {
	if !g.Defined {
		return ""
	}
	return strings.Replace(fmt.Sprintf("%.2f", g.Rounded()), ".", ",", 1)
}

// Spreadsheets may interpret names starting with these characters as formulas.
func textCell(s string) string {
	if trimmed := strings.TrimSpace(s); trimmed != "" && strings.ContainsAny(trimmed[:1], "=+-@") {
		return "'" + s
	}
	return s
}
