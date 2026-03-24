package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
)

// === EXERCISE: Build a Calculator RPC Server ===
//
// Run this with: go run server/main.go
// Then in another terminal: go run client/main.go

// Shared types — client and server must agree on these.
// In a real project, these would be in a shared package.
// REMEMBER: All fields must be Capitalized!

type MathArgs struct {
	A int
	B int
}

type MathReply struct {
	Result int
}

// Calculator is our RPC server.
type Calculator struct{}

// Add returns A + B.
// This one is done for you as an example.
func (c *Calculator) Add(args *MathArgs, reply *MathReply) error {
	reply.Result = args.A + args.B
	return nil
}

// TODO 1: Implement Multiply — returns A * B
//
// func (c *Calculator) Multiply(args *MathArgs, reply *MathReply) error {
//     ...
// }

// TODO 2: Implement Subtract — returns A - B
//
// func (c *Calculator) Subtract(args *MathArgs, reply *MathReply) error {
//     ...
// }

func main() {
	calc := new(Calculator)
	rpc.Register(calc)
	rpc.HandleHTTP()

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		log.Fatal("Listen error:", err)
	}
	fmt.Println("Calculator server listening on :1234")
	http.Serve(listener, nil)
}
