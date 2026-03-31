package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"sort"
	"sync"
	"time"
)

type SleepRecord struct {
	ID     int
	Millis int
}

func main() {
	var N, M int

	flag.IntVar(&N, "N", 0, "количество горутин")
	flag.IntVar(&M, "M", 0, "время сна")
	flag.Parse()

	if N < 0 || M < 0 {
		fmt.Println("Ошибка")
		return
	}

	var wg sync.WaitGroup

	results := make([]SleepRecord, N)

	var mu sync.Mutex

	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			SleepTime := rand.IntN(M + 1)

			time.Sleep(time.Duration(SleepTime) * time.Millisecond)

			mu.Lock()
			results[id] = SleepRecord{ID: id, Millis: SleepTime}
			mu.Unlock()
		}(i)
	}

	wg.Wait()

	sort.Slice(results, func(i, j int) bool {
		return results[i].Millis > results[j].Millis
	})

	fmt.Println("Результаты (номер горутины, время сна в мс):")
	for _, record := range results {
		fmt.Printf("Горутина %d: %d мс\n", record.ID, record.Millis)
	}
}
