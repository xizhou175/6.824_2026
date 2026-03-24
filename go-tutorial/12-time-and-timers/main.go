package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// === EXERCISE: Election Timeout Simulator ===
//
// Simulate Raft's election timeout mechanism:
// - A "leader" sends heartbeats every 100ms
// - A "follower" expects heartbeats. If none arrive within a random
//   timeout (300-500ms), the follower starts an "election"
// - The leader can be "killed" to simulate failure

// TODO 1: Implement the Follower.
// The follower should:
//   a. Pick a random election timeout (300-500ms)
//   b. Loop, checking every 10ms if the timeout has elapsed
//   c. On each iteration, check if a heartbeat was received (check lastHeartbeat)
//   d. If timeout elapsed without heartbeat: print "ELECTION STARTED" and pick a new timeout
//   e. If heartbeat received: reset the timeout timer
//   f. Stop when done channel is closed
//
// type Follower struct {
//     mu            sync.Mutex
//     lastHeartbeat time.Time
//     elections     int
// }
//
// func (f *Follower) ReceiveHeartbeat() {
//     f.mu.Lock()
//     defer f.mu.Unlock()
//     f.lastHeartbeat = time.Now()
// }
//
// func (f *Follower) Run(done chan struct{}) {
//     timeout := randomTimeout()
//     f.mu.Lock()
//     f.lastHeartbeat = time.Now()
//     f.mu.Unlock()
//
//     for {
//         select {
//         case <-done:
//             return
//         default:
//         }
//         time.Sleep(10 * time.Millisecond)
//
//         f.mu.Lock()
//         elapsed := time.Since(f.lastHeartbeat)
//         f.mu.Unlock()
//
//         if elapsed > timeout {
//             f.mu.Lock()
//             f.elections++
//             fmt.Printf("  [Follower] No heartbeat for %v — ELECTION #%d!\n", elapsed.Round(time.Millisecond), f.elections)
//             f.lastHeartbeat = time.Now()
//             f.mu.Unlock()
//             timeout = randomTimeout()
//         }
//     }
// }

func randomTimeout() time.Duration {
	ms := 300 + rand.Intn(200) // 300-500ms
	return time.Duration(ms) * time.Millisecond
}

// Leader sends heartbeats every 100ms until killed
func runLeader(follower interface{ ReceiveHeartbeat() }, kill, done chan struct{}) {
	for {
		select {
		case <-kill:
			fmt.Println("  [Leader] Killed!")
			<-done // wait for simulation to end
			return
		default:
		}
		follower.ReceiveHeartbeat()
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	_ = sync.Mutex{}
	_ = runLeader
	_ = randomTimeout

	fmt.Println("Complete the TODOs!")
	fmt.Println("")
	fmt.Println("Expected behavior:")
	fmt.Println("  1. Leader sends heartbeats, follower is happy (no elections)")
	fmt.Println("  2. Leader is killed after 1 second")
	fmt.Println("  3. Follower detects missing heartbeats and starts elections")
	fmt.Println("  4. Simulation ends after 3 seconds")

	// Uncomment after implementing Follower:
	//
	// done := make(chan struct{})
	// kill := make(chan struct{})
	// f := &Follower{}
	//
	// fmt.Println("=== Simulation Start ===")
	// go f.Run(done)
	// go runLeader(f, kill, done)
	//
	// // Phase 1: Leader alive for 1 second
	// fmt.Println("\n--- Leader is alive (sending heartbeats) ---")
	// time.Sleep(1 * time.Second)
	//
	// // Phase 2: Kill the leader
	// fmt.Println("\n--- Killing leader! ---")
	// close(kill)
	//
	// // Phase 3: Watch follower detect failure
	// time.Sleep(2 * time.Second)
	//
	// close(done)
	// time.Sleep(50 * time.Millisecond) // let goroutines exit
	//
	// f.mu.Lock()
	// fmt.Printf("\n=== Simulation End: %d elections started ===\n", f.elections)
	// f.mu.Unlock()
}
