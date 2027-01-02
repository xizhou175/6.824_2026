package kvraft

import (
	"bytes"
	"fmt"

	"6.5840/kvraft1/rsm"
	"6.5840/kvsrv1/rpc"
	"6.5840/labgob"
	"6.5840/labrpc"
	tester "6.5840/tester1"
)

type Value struct {
	Val     string
	Version rpc.Tversion
}

type KVServer struct {
	me  int
	rsm *rsm.RSM

	kvTb map[string]Value
}

// To type-cast req to the right type, take a look at Go's type switches or type
// assertions below:
//
// https://go.dev/tour/methods/16
// https://go.dev/tour/methods/15
func (kv *KVServer) DoOp(req any) any {
	switch args := req.(type) {
	case rpc.PutArgs:
		value, ok := kv.kvTb[args.Key]
		if !ok && args.Version != 0 {
			return rpc.PutReply{Err: rpc.ErrNoKey}
		}
		if value.Version != args.Version {
			return rpc.PutReply{Err: rpc.ErrVersion}
		}
		kv.kvTb[args.Key] = Value{Val: args.Value, Version: value.Version + 1}
		return rpc.PutReply{Err: rpc.OK}
	case rpc.GetArgs:
		value, ok := kv.kvTb[args.Key]
		if !ok {
			return rpc.GetReply{Err: rpc.ErrNoKey}
		}
		return rpc.GetReply{Value: value.Val, Version: value.Version, Err: rpc.OK}
	default:
		panic("unknown operation")
	}
}

func (kv *KVServer) Snapshot() []byte {
	var buf bytes.Buffer
	if err := labgob.NewEncoder(&buf).Encode(kv.kvTb); err != nil {
		panic(fmt.Errorf("encode KV snapshot: %w", err))
	}
	return buf.Bytes()
}

func (kv *KVServer) Restore(data []byte) {
	if len(data) == 0 {
		return
	}
	table := make(map[string]Value)
	if err := labgob.NewDecoder(bytes.NewReader(data)).Decode(&table); err != nil {
		panic(fmt.Errorf("decode KV snapshot: %w", err))
	}
	kv.kvTb = table
}

func (kv *KVServer) Get(args *rpc.GetArgs, reply *rpc.GetReply) {
	// Your code here. Use kv.rsm.Submit() to submit args
	// You can use go's type casts to turn the any return value
	// of Submit() into a GetReply: rep.(rpc.GetReply)
	err, res := kv.rsm.Submit(*args)
	if err != rpc.OK {
		reply.Err = err
		return
	}
	*reply = res.(rpc.GetReply)
}

func (kv *KVServer) Put(args *rpc.PutArgs, reply *rpc.PutReply) {
	// Your code here. Use kv.rsm.Submit() to submit args
	// You can use go's type casts to turn the any return value
	// of Submit() into a PutReply: rep.(rpc.PutReply)
	err, res := kv.rsm.Submit(*args)
	if err != rpc.OK {
		reply.Err = err
		return
	}
	*reply = res.(rpc.PutReply)
}

// StartKVServer() and MakeRSM() must return quickly, so they should
// start goroutines for any long-running work.
func StartKVServer(servers []*labrpc.ClientEnd, gid tester.Tgid, me int, persister *tester.Persister, maxraftstate int) []any {
	// call labgob.Register on structures you want
	// Go's RPC library to marshall/unmarshall.
	labgob.Register(rsm.Op{})
	labgob.Register(rpc.PutArgs{})
	labgob.Register(rpc.GetArgs{})

	kv := &KVServer{me: me, kvTb: make(map[string]Value)}

	kv.rsm = rsm.MakeRSM(servers, me, persister, maxraftstate, kv)
	// You may need initialization code here.
	return []any{kv, kv.rsm.Raft()}
}

func NewServer(tc *tester.TesterClnt, ends []*labrpc.ClientEnd, grp tester.Tgid, srv int, persister *tester.Persister) []any {
	return StartKVServer(ends, Gid, srv, persister, tester.MaxRaftState)
}
