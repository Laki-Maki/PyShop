package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Диапазон для поиска простых чисел
type Range struct {
	start int
	end   int
}

// Проверка числа на простоту
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

// Горутин поиска простых чисел
func findPrimes(ctx context.Context, r Range, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for i := r.start; i <= r.end; i++ {
		select {
		case <-ctx.Done():
			return
		default:
			if isPrime(i) {
				out <- i
			}
		}
	}
}

// Горутин записи в файл
func writePrimes(ctx context.Context, filename string, primes <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Ошибка создания файла:", err)
		return
	}
	defer file.Close()

	for {
		select {
		case <-ctx.Done():
			return
		case prime, ok := <-primes:
			if !ok {
				return
			}
			fmt.Fprintln(file, prime)
		}
	}
}

func parseRange(s string) (Range, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return Range{}, fmt.Errorf("неверный формат диапазона: %s", s)
	}
	start, err1 := strconv.Atoi(parts[0])
	end, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || start > end {
		return Range{}, fmt.Errorf("неверный диапазон: %s", s)
	}
	return Range{start: start, end: end}, nil
}

func main() {
	fileFlag := flag.String("file", "primes.txt", "Имя файла для вывода")
	timeoutFlag := flag.Int("timeout", 10, "Таймаут выполнения в секундах")
	rangeFlags := flag.String("range", "", "Диапазоны для поиска, через запятую (пример: 1:10,200:300)")

	flag.Parse()

	if *rangeFlags == "" {
		fmt.Println("Укажите хотя бы один диапазон через --range")
		return
	}

	rangeStrings := strings.Split(*rangeFlags, ",")
	ranges := []Range{}
	for _, rs := range rangeStrings {
		r, err := parseRange(rs)
		if err != nil {
			fmt.Println(err)
			return
		}
		ranges = append(ranges, r)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*timeoutFlag)*time.Second)
	defer cancel()

	primesChan := make(chan int, 100)
	var wg sync.WaitGroup

	// Запускаем запись в файл
	wg.Add(1)
	go writePrimes(ctx, *fileFlag, primesChan, &wg)

	// Запускаем поиск простых чисел в каждом диапазоне
	for _, r := range ranges {
		wg.Add(1)
		go findPrimes(ctx, r, primesChan, &wg)
	}

	// Закрываем канал, когда все горутины поиска завершены
	go func() {
		wg.Wait()
		close(primesChan)
	}()

	wg.Wait()
	fmt.Println("Поиск завершён. Результаты в файле:", *fileFlag)
}
