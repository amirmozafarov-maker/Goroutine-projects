package main

import (
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		os.Exit(1)
	}

	K, err := strconv.ParseUint(os.Args[1], 10, 0)
	if err != nil {
		fmt.Println("Error: K must be an unsigned integer")
		os.Exit(1)
	}

	if K == 0 {
		fmt.Println("Error: K must be greater than 0")
		os.Exit(1)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, os.Interrupt)

	stopChan := make(chan struct{})
	tickChan := make(chan string)

	go ticker(int(K), stopChan, tickChan)

	running := true
	tickCount := 0

	for running {
		select {
		case <-sigChan:
			fmt.Println("\nTermination")
			close(stopChan)
			running = false

		case msg, ok := <-tickChan:
			if !ok {
				running = false
			} else {
				fmt.Println(msg)
				tickCount++
			}
		}
	}
}

func ticker(intervalSec int, stop <-chan struct{}, output chan<- string) {
	defer close(output)

	tickNum := 1
	startTime := time.Now()

	for {
		for i := 0; i < intervalSec; i++ {
			select {
			case <-stop:
				return
			default:
				time.Sleep(1 * time.Second)
			}
		}

		select {
		case <-stop:
			return
		default:
			elapsed := time.Since(startTime).Seconds()
			output <- fmt.Sprintf("Tick %d since %.0f", tickNum, elapsed)
			tickNum++
		}
	}
}
