// Пакет stats содержит логику подсчета статистики текстовых файлов.
package stats

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrNotText возвращается, если входные данные не являются текстом в UTF-8.
var ErrNotText = errors.New("файл не является текстом в кодировке UTF-8")

// FileStats - статистика одного файла (или суммарная по всем файлам).
// Поля с заглавной буквы экспортируются, то есть видны из других пакетов.
type FileStats struct {
	Name  string         `json:"name"`
	Lines int            `json:"lines"`
	Words int            `json:"words"`
	Runes int            `json:"runes"` // количество символов Unicode, а не байт
	Freq  map[string]int `json:"-"`     // частоты слов, в JSON не выводятся
}

// New создает пустую статистику. Конструкторов в Go нет,
// по соглашению их роль выполняют функции New...
func New(name string) FileStats {
	return FileStats{Name: name, Freq: make(map[string]int)}
}

// Count читает текст из любого источника, реализующего интерфейс io.Reader:
// файла, строки, сетевого соединения и т.д.
func Count(name string, r io.Reader) (FileStats, error) {
	result := New(name)
	reader := bufio.NewReader(r)

	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			if !utf8.ValidString(line) {
				return FileStats{}, ErrNotText
			}
			result.addLine(line)
		}
		if errors.Is(err, io.EOF) {
			return result, nil
		}
		if err != nil {
			return FileStats{}, err
		}
	}
}

// addLine - метод с получателем-указателем: он изменяет саму структуру.
func (s *FileStats) addLine(line string) {
	s.Lines++
	s.Runes += utf8.RuneCountInString(line)

	// Словом считается непрерывная последовательность букв, цифр и дефисов.
	words := strings.FieldsFunc(line, func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsDigit(c) && c != '-'
	})
	for _, w := range words {
		w = strings.Trim(strings.ToLower(w), "-")
		if w == "" { // одиночное тире не является словом
			continue
		}
		s.Words++
		s.Freq[w]++
	}
}

// CountFile открывает файл и подсчитывает его статистику.
func CountFile(path string) (FileStats, error) {
	f, err := os.Open(path)
	if err != nil {
		return FileStats{}, fmt.Errorf("открытие файла: %w", err)
	}
	// defer гарантирует закрытие файла при любом выходе из функции.
	defer f.Close()

	s, err := Count(path, f)
	if err != nil {
		// %w "оборачивает" ошибку, сохраняя возможность проверки errors.Is.
		return FileStats{}, fmt.Errorf("чтение файла %s: %w", path, err)
	}
	return s, nil
}

// Merge добавляет к статистике s статистику other.
func (s *FileStats) Merge(other FileStats) {
	s.Lines += other.Lines
	s.Words += other.Words
	s.Runes += other.Runes
	for w, n := range other.Freq {
		s.Freq[w] += n
	}
}

// Pair - обобщенная (generic) пара "ключ - значение".
type Pair[K cmp.Ordered] struct {
	Key   K   `json:"word"`
	Count int `json:"count"`
}

// TopN возвращает n самых частых ключей. Параметр типа K позволяет
// использовать функцию для словарей с любыми упорядочиваемыми ключами.
func TopN[K cmp.Ordered](freq map[K]int, n int) []Pair[K] {
	pairs := make([]Pair[K], 0, len(freq))
	for k, v := range freq {
		pairs = append(pairs, Pair[K]{Key: k, Count: v})
	}
	// Порядок обхода map в Go случаен, поэтому при равных частотах
	// дополнительно сортируем по ключу.
	slices.SortFunc(pairs, func(a, b Pair[K]) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Key, b.Key))
	})
	return pairs[:max(0, min(n, len(pairs)))]
}
