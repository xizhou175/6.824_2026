//go:build ignore

package main

import (
	"fmt"
	"time"
)

func generate(out chan<- int) {
	for i := 1; i <= 5; i++ {
		out <- i
	}
	close(out)
}

func square(in <-chan int, out chan<- int) {
	for num := range in {
		out <- num * num
	}
	close(out)
}

func printer(in <-chan int) {
	for num := range in {
		fmt.Println(num)
	}
}

func main() {
	nums := make(chan int)
	squares := make(chan int)

	go generate(nums)
	go square(nums, squares)
	printer(squares)

	// Bonus: select with timeout
	fmt.Println("\n=== Bonus: Select with Timeout ===")
	ch := make(chan string)
	go func() {
		time.Sleep(2 * time.Second)
		ch <- "slow result"
	}()

	select {
	case result := <-ch:
		fmt.Println("Got:", result)
	case <-time.After(1 * time.Second):
		fmt.Println("Timed out! (this is how Raft election timeouts work)")
	}
}
