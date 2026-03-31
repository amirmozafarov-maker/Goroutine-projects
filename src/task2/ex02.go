package main

import (
	"fmt"
	"os"
	"strconv"
)

func generator(K, N int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		for i := K; i <= N; i++ {
			ch <- i
		}
	}()

	return ch
}

func square(in <-chan int) <-chan int {
	ch := make(chan int)

	go func() {
		defer close(ch)
		for num := range in {
			ch <- num * num
		}
	}()

	return ch
}

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run main.go K N")
		fmt.Println("Example: go run main.go 1 10")
		os.Exit(1)
	}

	K, err1 := strconv.Atoi(os.Args[1])
	N, err2 := strconv.Atoi(os.Args[2])

	if err1 != nil || err2 != nil {
		fmt.Println("Error: K and N must be integers")
		os.Exit(1)
	}

	genChan := generator(K, N)

	squareChan := square(genChan)

	for result := range squareChan {
		fmt.Println(result)
	}
}
