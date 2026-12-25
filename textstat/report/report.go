// Пакет report выводит результаты в разных форматах.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	"textstat/stats"
)

// Report - данные отчета.
type Report struct {
	Files []stats.FileStats    `json:"files"`
	Total stats.FileStats      `json:"total"`
	Top   []stats.Pair[string] `json:"top"`
}

// Reporter - интерфейс формата вывода. Тип реализует его неявно:
// достаточно иметь метод Write с такой сигнатурой.
type Reporter interface {
	Write(w io.Writer, r Report) error
}

// Table выводит отчет в виде таблицы.
type Table struct{}

// JSON выводит отчет в формате JSON.
type JSON struct{}

// Write реализует Reporter для таблицы.
func (Table) Write(w io.Writer, r Report) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "Файл\tСтрок\tСлов\tСимволов")
	for _, f := range r.Files {
		fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n", f.Name, f.Lines, f.Words, f.Runes)
	}
	t := r.Total
	fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n", t.Name, t.Lines, t.Words, t.Runes)
	// Flush возвращает ошибку записи, если она произошла.
	if err := tw.Flush(); err != nil {
		return err
	}
	fmt.Fprintln(w, "\nСамые частые слова:")
	for i, p := range r.Top {
		if _, err := fmt.Fprintf(w, "%2d. %s - %d\n", i+1, p.Key, p.Count); err != nil {
			return err
		}
	}
	return nil
}

// Write реализует Reporter для JSON.
func (JSON) Write(w io.Writer, r Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
