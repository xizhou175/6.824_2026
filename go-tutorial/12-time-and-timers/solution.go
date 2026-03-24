//go:build ignore

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Follower struct {
	mu            sync.Mutex
	lastHeartbeat time.Time
	elections     int
}

func (f *Follower) ReceiveHeartbeat() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lastHeartbeat = time.Now()
}

func (f *Follower) Run(done chan struct{}) {
	timeout := randomTimeout()
	f.mu.Lock()
	f.lastHeartbeat = time.Now()
	f.mu.Unlock()

	for {
		select {
		case <-done:
			return
		default:
		}
		time.Sleep(10 * time.Millisecond)

		f.mu.Lock()
		elapsed := time.Since(f.lastHeartbeat)
		f.mu.Unlock()

		if elapsed > timeout {
			f.mu.Lock()
			f.elections++
			fmt.Printf("  [Follower] No heartbeat for %v - ELECTION #%d!\n",
				elapsed.Round(time.Millisecond), f.elections)
			f.lastHeartbeat = time.Now()
			f.mu.Unlock()
			timeout = randomTimeout()
		}
	}
}

func randomTimeout() time.Duration {
	ms := 300 + rand.Intn(200)
	return time.Duration(ms) * time.Millisecond
}

func runLeader(follower interface{ ReceiveHeartbeat() }, kill, done chan struct{}) {
	for {
		select {
		case <-kill:
			fmt.Println("  [Leader] Killed!")
			<-done
			return
		default:
		}
		follower.ReceiveHeartbeat()
		time.Sleep(100 * time.Millisecond)
	}
}

func main() {
	done := make(chan struct{})
	kill := make(chan struct{})
	f := &Follower{}

	fmt.Println("=== Simulation Start ===")
	go f.Run(done)
	go runLeader(f, kill, done)

	fmt.Println("\n--- Leader is alive (sending heartbeats) ---")
	time.Sleep(1 * time.Second)

	fmt.Println("\n--- Killing leader! ---")
	close(kill)

	time.Sleep(2 * time.Second)

	close(done)
	time.Sleep(50 * time.Millisecond)

	f.mu.Lock()
	fmt.Printf("\n=== Simulation End: %d elections started ===\n", f.elections)
	f.mu.Unlock()
}
