//go:build ignore

package main

import (
	"fmt"
	"log"
	"net/rpc"
)

type MathArgs struct {
	A int
	B int
}

type MathReply struct {
	Result int
}

func main() {
	client, err := rpc.DialHTTP("tcp", "localhost:1234")
	if err != nil {
		log.Fatal("Connection failed:", err)
	}
	defer client.Close()

	args := MathArgs{A: 10, B: 3}

	// Add
	reply := MathReply{}
	client.Call("Calculator.Add", &args, &reply)
	fmt.Printf("Add(%d, %d) = %d\n", args.A, args.B, reply.Result)

	// Multiply
	reply = MathReply{}
	client.Call("Calculator.Multiply", &args, &reply)
	fmt.Printf("Multiply(%d, %d) = %d\n", args.A, args.B, reply.Result)

	// Subtract
	reply = MathReply{}
	client.Call("Calculator.Subtract", &args, &reply)
	fmt.Printf("Subtract(%d, %d) = %d\n", args.A, args.B, reply.Result)
}
