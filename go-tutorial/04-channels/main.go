package main

import (
	"fmt"
	"time"
)

// === EXERCISE: Build a Processing Pipeline ===
//
// Create a 3-stage pipeline connected by channels:
//
//   generate -> square -> print
//
// Stage 1 (generate): sends numbers 1, 2, 3, 4, 5 into a channel, then closes it
// Stage 2 (square):   reads numbers, squares them, sends results to another channel
// Stage 3 (print):    reads squared numbers and prints them
//
// Each stage runs in its own goroutine.

// TODO 1: Write a function that sends numbers 1-5 into a channel, then closes it.
//
// func generate(out chan<- int) {
//     for i := 1; i <= 5; i++ {
//         out <- i
//     }
//     close(out)
// }
//
// Note: "chan<- int" means this function can ONLY SEND to this channel.
// This is optional but makes your intent clear.

// TODO 2: Write a function that reads from 'in', squares each number,
// sends the result to 'out', then closes 'out'.
//
// func square(in <-chan int, out chan<- int) {
//     for num := range in {    // range loops until channel is closed
//         out <- num * num
//     }
//     close(out)
// }
//
// Note: "<-chan int" means this function can ONLY RECEIVE from this channel.

// TODO 3: Write a function that reads from 'in' and prints each value.
//
// func print(in <-chan int) {
//     for num := range in {
//         fmt.Println(num)
//     }
// }

func main() {
	// TODO 4: Create two channels, launch the pipeline, and wait for it.
	//
	// Steps:
	//   1. Create channel 'nums' (for generate -> square)
	//   2. Create channel 'squares' (for square -> print)
	//   3. Launch generate(nums) as a goroutine
	//   4. Launch square(nums, squares) as a goroutine
	//   5. Call print(squares) in main (this blocks until done)
	//
	// Expected output (order guaranteed because pipeline is sequential):
	//   1
	//   4
	//   9
	//   16
	//   25

	fmt.Println("Complete the TODOs to build the pipeline!")

	// === BONUS: Select with Timeout ===
	// After you finish the pipeline, try this:
	// Uncomment the code below to see how select + timeout works.

	// ch := make(chan string)
	// go func() {
	//     time.Sleep(2 * time.Second)
	//     ch <- "slow result"
	// }()
	//
	// select {
	// case result := <-ch:
	//     fmt.Println("Got:", result)
	// case <-time.After(1 * time.Second):
	//     fmt.Println("Timed out! (this is how Raft election timeouts work)")
	// }

	_ = time.After // suppress unused import warning; remove when using bonus
}
