// Программа textstat - параллельный анализатор текстовых файлов.
//
// Использование:
//
//	textstat [-top N] [-workers N] [-format table|json] файл...
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"

	"textstat/report"
	"textstat/stats"
)

func main() {
	// Вся работа вынесена в run, чтобы ее можно было тестировать.
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run возвращает код завершения: 0 - успех, 1 - ошибки обработки,
// 2 - неверные аргументы.
func run(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("textstat", flag.ContinueOnError)
	fs.SetOutput(errOut)
	top := fs.Int("top", 5, "количество самых частых слов")
	workers := fs.Int("workers", runtime.NumCPU(), "количество горутин-обработчиков")
	format := fs.String("format", "table", "формат вывода: table или json")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	// Словарь "имя формата - реализация интерфейса".
	reporters := map[string]report.Reporter{
		"table": report.Table{},
		"json":  report.JSON{},
	}
	reporter, ok := reporters[*format] // идиома "comma ok"
	if !ok {
		fmt.Fprintf(errOut, "неизвестный формат: %q\n", *format)
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprintln(errOut, "не указаны файлы для анализа")
		return 2
	}

	code := 0
	total := stats.New("ИТОГО")
	rep := report.Report{Files: []stats.FileStats{}}

	// Ошибка в одном файле не прерывает обработку остальных.
	for _, res := range stats.Process(fs.Args(), *workers) {
		if res.Err != nil {
			fmt.Fprintln(errOut, "ошибка:", res.Err)
			code = 1
			continue
		}
		rep.Files = append(rep.Files, res.Stats)
		total.Merge(res.Stats)
	}
	rep.Total = total
	rep.Top = stats.TopN(total.Freq, *top)

	if err := reporter.Write(out, rep); err != nil {
		fmt.Fprintln(errOut, "ошибка вывода:", err)
		return 1
	}
	return code
}
