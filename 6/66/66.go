package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"sync"
	"time"
)

type Job struct {
	ID   int
	Line string
}

type JobResult struct {
	ID       int
	Worker   int
	Original string
	Reversed string
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func worker(id int, jobs <-chan Job, results chan<- JobResult, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		time.Sleep(time.Duration(20+rand.Intn(60)) * time.Millisecond)
		results <- JobResult{ID: job.ID, Worker: id, Original: job.Line, Reversed: reverse(job.Line)}
	}
}

func createSampleFile(path string) error {
	lines := []string{
		"Hello, world!", "Привет, мир!", "Горутины и каналы",
		"Worker pool", "Конкурентность", "select и mutex",
		"Последняя строка",
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, l := range lines {
		fmt.Fprintln(f, l)
	}
	return nil
}

func main() {
	numWorkers := flag.Int("workers", 5, "количество воркеров в пуле")
	inputPath := flag.String("input", "", "входной файл (по умолчанию создаётся sample_input.txt)")
	outputPath := flag.String("output", "", "выходной файл (по умолчанию вывод в консоль)")
	flag.Parse()

	if *numWorkers < 1 {
		*numWorkers = 1
	}

	input := *inputPath
	if input == "" {
		input = "sample_input.txt"
		if err := createSampleFile(input); err != nil {
			fmt.Fprintln(os.Stderr, "не удалось создать пример файла:", err)
			os.Exit(1)
		}
		fmt.Printf("Входной файл не указан — создан %s\n", input)
	}

	file, err := os.Open(input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "не удалось открыть файл:", err)
		os.Exit(1)
	}
	defer file.Close()

	jobs := make(chan Job)
	results := make(chan JobResult)

	var wg sync.WaitGroup
	for w := 1; w <= *numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	go func() {
		defer close(jobs)
		scanner := bufio.NewScanner(file)
		id := 0
		for scanner.Scan() {
			id++
			jobs <- Job{ID: id, Line: scanner.Text()}
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintln(os.Stderr, "ошибка чтения файла:", err)
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	var all []JobResult
	for r := range results {
		all = append(all, r)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID }) 

	out := os.Stdout
	if *outputPath != "" {
		f, err := os.Create(*outputPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "не удалось создать выходной файл:", err)
			os.Exit(1)
		}
		defer f.Close()
		out = f
		fmt.Printf("Воркеров: %d, обработано строк: %d, результат записан в %s\n",
			*numWorkers, len(all), *outputPath)
	}
	for _, r := range all {
		fmt.Fprintf(out, "#%d [воркер %d] %q → %q\n", r.ID, r.Worker, r.Original, r.Reversed)
	}
}
