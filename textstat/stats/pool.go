package stats

import "sync"

// Result - результат обработки одного файла: статистика либо ошибка.
type Result struct {
	Stats FileStats
	Err   error
}

// Process обрабатывает файлы пулом из workers горутин.
// Результаты возвращаются в том же порядке, что и пути.
func Process(paths []string, workers int) []Result {
	results := make([]Result, len(paths))
	jobs := make(chan int) // канал заданий: передаются номера файлов

	var wg sync.WaitGroup // счетчик работающих горутин
	for range max(1, workers) {
		wg.Add(1)
		go func() { // запуск горутины
			defer wg.Done()
			// Цикл завершается, когда канал закрыт и опустошен.
			for i := range jobs {
				s, err := CountFile(paths[i])
				// Каждая горутина пишет только в свой элемент среза,
				// поэтому мьютекс не нужен.
				results[i] = Result{Stats: s, Err: err}
			}
		}()
	}

	for i := range paths {
		jobs <- i
	}
	close(jobs) // сообщаем горутинам, что заданий больше нет
	wg.Wait()   // ждем завершения всех горутин
	return results
}
