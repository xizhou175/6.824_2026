package lock

import (
	"time"

	"6.5840/kvsrv1/rpc"
	"6.5840/kvtest1"
)

type Lock struct {
	// IKVClerk is a go interface for k/v clerks: the interface hides
	// the specific Clerk type of ck but promises that ck supports
	// Put and Get.  The tester passes the clerk in when calling
	// MakeLock().
	ck kvtest.IKVClerk
	// You may add code here
	lockname string
	owner    string
}

// The tester calls MakeLock() and passes in a k/v clerk; your code can
// perform a Put or Get by calling lk.ck.Put() or lk.ck.Get().
//
// This interface supports multiple locks by means of the
// lockname argument; locks with different names should be
// independent.
func MakeLock(ck kvtest.IKVClerk, lockname string) *Lock {
	lk := &Lock{
		ck:       ck,
		lockname: lockname,
		owner:    kvtest.RandValue(8),
	}
	// You may add code here
	return lk
}

func (lk *Lock) Acquire() {
	for {
		value, version, err := lk.ck.Get(lk.lockname)
		switch err {
		case rpc.ErrNoKey:
			if lk.acquire(0) {
				return
			}
		case rpc.OK:
			if value == "" && lk.acquire(version) {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (lk *Lock) acquire(version rpc.Tversion) bool {
	err := lk.ck.Put(lk.lockname, lk.owner, version)
	if err == rpc.OK {
		return true
	}
	if err == rpc.ErrMaybe {
		value, _, getErr := lk.ck.Get(lk.lockname)
		return getErr == rpc.OK && value == lk.owner
	}
	return false
}

func (lk *Lock) Release() {
	for {
		value, version, err := lk.ck.Get(lk.lockname)
		if err == rpc.ErrNoKey {
			return
		}
		if err == rpc.OK && value == lk.owner {
			putErr := lk.ck.Put(lk.lockname, "", version)
			if putErr == rpc.OK {
				return
			}
			if putErr == rpc.ErrMaybe {
				value, _, getErr := lk.ck.Get(lk.lockname)
				if getErr == rpc.ErrNoKey || (getErr == rpc.OK && value != lk.owner) {
					return
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
}
