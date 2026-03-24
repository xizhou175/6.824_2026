//go:build ignore

package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"sort"
	"sync"
)

type KVStore struct {
	mu   sync.Mutex
	data map[string]string
}

func NewKVStore() *KVStore {
	return &KVStore{
		data: make(map[string]string),
	}
}

func (kv *KVStore) Put(key, value string) {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	kv.data[key] = value
}

func (kv *KVStore) Get(key string) (string, bool) {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	val, ok := kv.data[key]
	return val, ok
}

func (kv *KVStore) Delete(key string) bool {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	_, existed := kv.data[key]
	delete(kv.data, key)
	return existed
}

func (kv *KVStore) Keys() []string {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	keys := make([]string, 0, len(kv.data))
	for k := range kv.data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (kv *KVStore) Len() int {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	return len(kv.data)
}

func (kv *KVStore) Save() []byte {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	enc.Encode(kv.data)
	return buf.Bytes()
}

func (kv *KVStore) Load(data []byte) {
	kv.mu.Lock()
	defer kv.mu.Unlock()
	r := bytes.NewBuffer(data)
	dec := gob.NewDecoder(r)
	dec.Decode(&kv.data)
}

func main() {
	kv := NewKVStore()
	kv.Put("name", "Alice")
	kv.Put("age", "25")
	kv.Put("city", "New York")

	val, ok := kv.Get("name")
	fmt.Printf("Get 'name': %q (found: %v)\n", val, ok)

	fmt.Println("Keys:", kv.Keys())
	fmt.Println("Count:", kv.Len())

	saved := kv.Save()
	fmt.Printf("Saved %d bytes\n", len(saved))

	kv2 := NewKVStore()
	kv2.Load(saved)
	val2, _ := kv2.Get("name")
	fmt.Printf("Loaded store - Get 'name': %q\n", val2)

	existed := kv.Delete("age")
	fmt.Printf("Delete 'age': existed=%v, remaining keys=%v\n", existed, kv.Keys())
}
