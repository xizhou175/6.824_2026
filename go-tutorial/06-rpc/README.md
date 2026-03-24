# 06: RPC (Remote Procedure Calls)

## The Idea

Imagine calling a friend on the phone and asking them to do math for you.
You say "what's 3 + 5?", they calculate it, and tell you "8".
You didn't do the math yourself — someone else did it remotely.

**RPC** = calling a function on another computer (or process) as if it were local.

## How Go RPC Works

Three pieces:
1. **Shared types**: Args and Reply structs (both sides know the format)
2. **Server**: Registers methods that clients can call
3. **Client**: Calls those methods remotely

```
Client                          Server
  |                               |
  |-- Send Args via network ----->|
  |                               | Execute method
  |<-- Receive Reply -------------|
  |                               |
```

## Step by Step

### 1. Define shared types (ALL FIELDS MUST BE CAPITALIZED)

```go
type MathArgs struct {
    A int    // Capitalized = exported = RPC can see it
    B int
}

type MathReply struct {
    Result int
}
```

### 2. Server: register methods

```go
type MathServer struct{}

// Method signature: pointer receiver, pointer args, pointer reply, no return
func (s *MathServer) Add(args *MathArgs, reply *MathReply) error {
    reply.Result = args.A + args.B
    return nil
}
```

### 3. Client: call methods

```go
client, _ := rpc.DialHTTP("tcp", "localhost:1234")

args := MathArgs{A: 3, B: 5}
reply := MathReply{}
err := client.Call("MathServer.Add", &args, &reply)

fmt.Println(reply.Result) // 8
```

## Key Rules for 6.824

1. **Capitalize everything** in Args/Reply structs — lowercase fields are invisible to RPC
2. Server methods must have signature: `func (t *T) Method(args *Args, reply *Reply) error`
3. Always check if the RPC call succeeded (`err != nil` or `ok == false`)
4. Never hold a mutex while making an RPC call — it might block forever

## Exercise

Open `server/main.go` and `client/main.go` to build a calculator RPC service.
Run the server first, then the client in another terminal.
