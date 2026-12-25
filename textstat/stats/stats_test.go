package stats

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Табличный тест - принятый в Go способ проверки набора случаев.
func TestCount(t *testing.T) {
	cases := []struct {
		name                string
		text                string
		lines, words, runes int
	}{
		{"пустой текст", "", 0, 0, 0},
		{"без перевода строки", "Привет, мир", 1, 2, 11},
		{"две строки", "a b\nc\n", 2, 3, 6},
		{"тире и дефис", "Go - это что-то\n", 1, 3, 16},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, err := Count(c.name, strings.NewReader(c.text))
			if err != nil {
				t.Fatal(err)
			}
			if s.Lines != c.lines || s.Words != c.words || s.Runes != c.runes {
				t.Errorf("получено %d/%d/%d, ожидалось %d/%d/%d",
					s.Lines, s.Words, s.Runes, c.lines, c.words, c.runes)
			}
		})
	}
}

func TestNotText(t *testing.T) {
	_, err := Count("bin", strings.NewReader("\xff\xfe\x00"))
	if !errors.Is(err, ErrNotText) {
		t.Errorf("ожидалась ErrNotText, получено %v", err)
	}
}

func TestTopN(t *testing.T) {
	got := TopN(map[string]int{"b": 2, "a": 2, "c": 5}, 2)
	if len(got) != 2 || got[0].Key != "c" || got[1].Key != "a" {
		t.Errorf("неверный результат: %v", got)
	}
	if len(TopN(map[string]int{"a": 1}, -1)) != 0 {
		t.Error("при отрицательном n ожидался пустой срез")
	}
}

func TestProcess(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.txt")
	if err := os.WriteFile(good, []byte("раз два три\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res := Process([]string{good, filepath.Join(dir, "none.txt")}, 4)
	if res[0].Err != nil || res[0].Stats.Words != 3 {
		t.Errorf("первый файл: %+v", res[0])
	}
	if !errors.Is(res[1].Err, fs.ErrNotExist) {
		t.Errorf("второй файл: ожидалась ошибка отсутствия, получено %v", res[1].Err)
	}
}
