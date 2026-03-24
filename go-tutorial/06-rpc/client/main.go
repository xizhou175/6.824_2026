package main

import (
	"fmt"
	"log"
	"net/rpc"
)

// Same types as the server — must match exactly!
type MathArgs struct {
	A int
	B int
}

type MathReply struct {
	Result int
}

func main() {
	// Connect to the server
	client, err := rpc.DialHTTP("tcp", "localhost:1234")
	if err != nil {
		log.Fatal("Connection failed:", err)
	}
	defer client.Close()

	// --- Call Add (example) ---
	args := MathArgs{A: 10, B: 3}
	reply := MathReply{}
	err = client.Call("Calculator.Add", &args, &reply)
	if err != nil {
		log.Fatal("RPC error:", err)
	}
	fmt.Printf("Add(%d, %d) = %d\n", args.A, args.B, reply.Result)

	// TODO 3: Call Multiply(10, 3) and print the result.
	// Follow the same pattern as Add above:
	//   1. Set args
	//   2. Create a fresh reply
	//   3. Call client.Call("Calculator.Multiply", &args, &reply)
	//   4. Print result

	// TODO 4: Call Subtract(10, 3) and print the result.

	fmt.Println("\nComplete the TODOs to test Multiply and Subtract!")
}
