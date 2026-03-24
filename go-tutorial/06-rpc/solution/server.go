//go:build ignore

package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/rpc"
)

type MathArgs struct {
	A int
	B int
}

type MathReply struct {
	Result int
}

type Calculator struct{}

func (c *Calculator) Add(args *MathArgs, reply *MathReply) error {
	reply.Result = args.A + args.B
	return nil
}

func (c *Calculator) Multiply(args *MathArgs, reply *MathReply) error {
	reply.Result = args.A * args.B
	return nil
}

func (c *Calculator) Subtract(args *MathArgs, reply *MathReply) error {
	reply.Result = args.A - args.B
	return nil
}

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
