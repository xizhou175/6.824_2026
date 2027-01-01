package raft

// The file ../raftapi/raftapi.go defines the interface that raft must
// expose to servers (or the tester), but see comments below for each
// of these functions for more details.
//
// In addition,  Make() creates a new raft peer that implements the
// raft interface.

import (
	"bytes"
	"math/rand"
	"sync"
	"time"

	"6.5840/labgob"
	"6.5840/labrpc"
	"6.5840/raftapi"
	"6.5840/tester1"
)

// A Go object implementing a single Raft peer.
type Raft struct {
	mu        sync.Mutex          // Lock to protect shared access to this peer's state
	peers     []*labrpc.ClientEnd // RPC end points of all peers
	persister *tester.Persister   // Object to hold this peer's persisted state
	me        int                 // this peer's index into peers[]

	// Your data here (3A, 3B, 3C).
	// Look at the paper's Figure 2 for a description of what
	// state a Raft server must maintain.
	currentTerm      int
	votedFor         int
	state            raftState
	electionDeadline time.Time
	lastHeartbeat    time.Time
	votesReceived    int
	log              []LogEntry
	snapshotIndex    int
	snapshotTerm     int
	snapshot         []byte
	commitIndex      int
	lastApplied      int
	nextIndex        []int
	matchIndex       []int
	applyCh          chan raftapi.ApplyMsg
	applyReady       *sync.Cond
	inFlight         []int
}

type LogEntry struct {
	Command interface{}
	Term    int
}

type raftState uint8

const (
	follower raftState = iota
	candidate
	leader
)

// return currentTerm and whether this server
// believes it is the leader.
func (rf *Raft) GetState() (int, bool) {
	rf.mu.Lock()
	defer rf.mu.Unlock()
	return rf.currentTerm, rf.state == leader
}

// save Raft's persistent state to stable storage,
// where it can later be retrieved after a crash and restart.
// see paper's Figure 2 for a description of what should be persistent.
// before you've implemented snapshots, you should pass nil as the
// second argument to persister.Save().
// after you've implemented snapshots, pass the current snapshot
// (or nil if there's not yet a snapshot).
func (rf *Raft) persist() {
	w := new(bytes.Buffer)
	e := labgob.NewEncoder(w)
	_ = e.Encode(rf.currentTerm)
	_ = e.Encode(rf.votedFor)
	_ = e.Encode(rf.log)
	_ = e.Encode(rf.snapshotIndex)
	_ = e.Encode(rf.snapshotTerm)
	rf.persister.Save(w.Bytes(), rf.snapshot)
}

// restore previously persisted state.
func (rf *Raft) readPersist(data []byte) {
	if data == nil || len(data) < 1 { // bootstrap without any state?
		return
	}
	r := bytes.NewBuffer(data)
	d := labgob.NewDecoder(r)
	var currentTerm int
	var votedFor int
	var logEntries []LogEntry
	var snapshotIndex int
	var snapshotTerm int
	if d.Decode(&currentTerm) != nil ||
		d.Decode(&votedFor) != nil ||
		d.Decode(&logEntries) != nil ||
		d.Decode(&snapshotIndex) != nil ||
		d.Decode(&snapshotTerm) != nil {
		return
	}
	rf.currentTerm = currentTerm
	rf.votedFor = votedFor
	if len(logEntries) > 0 {
		rf.log = logEntries
	}
	rf.snapshotIndex = snapshotIndex
	rf.snapshotTerm = snapshotTerm
}

// how many bytes in Raft's persisted log?
func (rf *Raft) PersistBytes() int {
	rf.mu.Lock()
	defer rf.mu.Unlock()
	return rf.persister.RaftStateSize()
}

// the service says it has created a snapshot that has
// all info up to and including index. this means the
// service no longer needs the log through (and including)
// that index. Raft should now trim its log as much as possible.
func (rf *Raft) Snapshot(index int, snapshot []byte) {
	rf.mu.Lock()
	defer rf.mu.Unlock()
	if index <= rf.snapshotIndex || index > rf.lastApplied {
		return
	}
	term := rf.termAt(index)
	offset := index - rf.snapshotIndex
	rf.log = append([]LogEntry{{Term: term}}, rf.log[offset+1:]...)
	rf.snapshotIndex = index
	rf.snapshotTerm = term
	rf.snapshot = append([]byte(nil), snapshot...)
	rf.persist()
}

// example RequestVote RPC arguments structure.
// field names must start with capital letters!
type RequestVoteArgs struct {
	Term         int
	CandidateID  int
	LastLogIndex int
	LastLogTerm  int
}

// example RequestVote RPC reply structure.
// field names must start with capital letters!
type RequestVoteReply struct {
	Term        int
	VoteGranted bool
}

// example RequestVote RPC handler.
func (rf *Raft) RequestVote(args *RequestVoteArgs, reply *RequestVoteReply) {
	rf.mu.Lock()
	defer rf.mu.Unlock()

	reply.Term = rf.currentTerm
	reply.VoteGranted = false
	if args.Term < rf.currentTerm {
		return
	}
	if args.Term > rf.currentTerm {
		rf.becomeFollowerLocked(args.Term)
	}
	reply.Term = rf.currentTerm
	lastLogIndex := rf.lastLogIndex()
	lastLogTerm := rf.termAt(lastLogIndex)
	upToDate := args.LastLogTerm > lastLogTerm ||
		(args.LastLogTerm == lastLogTerm && args.LastLogIndex >= lastLogIndex)
	if (rf.votedFor == -1 || rf.votedFor == args.CandidateID) && upToDate {
		rf.votedFor = args.CandidateID
		rf.resetElectionDeadlineLocked()
		rf.persist()
		reply.VoteGranted = true
	}
}

type AppendEntriesArgs struct {
	Term         int
	LeaderID     int
	PrevLogIndex int
	PrevLogTerm  int
	Entries      []LogEntry
	LeaderCommit int
}

type AppendEntriesReply struct {
	Term    int
	Success bool
	XTerm   int
	XIndex  int
	XLen    int
}

type InstallSnapshotArgs struct {
	Term              int
	LeaderID          int
	LastIncludedIndex int
	LastIncludedTerm  int
	Data              []byte
}

type InstallSnapshotReply struct {
	Term int
}

func (rf *Raft) AppendEntries(args *AppendEntriesArgs, reply *AppendEntriesReply) {
	rf.mu.Lock()
	defer rf.mu.Unlock()

	reply.Term = rf.currentTerm
	reply.Success = false
	if args.Term < rf.currentTerm {
		return
	}
	if args.Term > rf.currentTerm {
		rf.becomeFollowerLocked(args.Term)
	} else if rf.state != follower {
		rf.state = follower
	}
	rf.resetElectionDeadlineLocked()
	if args.PrevLogIndex < rf.snapshotIndex || args.PrevLogIndex > rf.lastLogIndex() ||
		rf.termAt(args.PrevLogIndex) != args.PrevLogTerm {
		reply.XLen = rf.lastLogIndex() + 1
		if args.PrevLogIndex < rf.snapshotIndex {
			reply.XTerm = -1
			reply.XIndex = rf.snapshotIndex + 1
		} else if args.PrevLogIndex > rf.lastLogIndex() {
			reply.XTerm = -1
			reply.XIndex = rf.lastLogIndex() + 1
		} else {
			reply.XTerm = rf.termAt(args.PrevLogIndex)
			reply.XIndex = args.PrevLogIndex
			for reply.XIndex > rf.snapshotIndex && rf.termAt(reply.XIndex-1) == reply.XTerm {
				reply.XIndex--
			}
		}
		reply.Term = rf.currentTerm
		return
	}
	logChanged := false
	for i, entry := range args.Entries {
		index := args.PrevLogIndex + 1 + i
		if index <= rf.lastLogIndex() {
			if rf.termAt(index) != entry.Term {
				rf.log = append([]LogEntry(nil), rf.log[:index-rf.snapshotIndex]...)
				rf.log = append(rf.log, args.Entries[i:]...)
				logChanged = true
				break
			}
		} else {
			rf.log = append(rf.log, args.Entries[i:]...)
			logChanged = true
			break
		}
	}
	if logChanged {
		rf.persist()
	}
	// An older RPC may only verify a prefix of the local log.
	if commit := min(args.LeaderCommit, args.PrevLogIndex+len(args.Entries)); commit > rf.commitIndex {
		rf.commitIndex = commit
		rf.applyReady.Signal()
	}

	reply.Term = rf.currentTerm
	reply.Success = true
}

func (rf *Raft) InstallSnapshot(args *InstallSnapshotArgs, reply *InstallSnapshotReply) {
	rf.mu.Lock()
	defer rf.mu.Unlock()
	reply.Term = rf.currentTerm
	if args.Term < rf.currentTerm {
		return
	}
	if args.Term > rf.currentTerm {
		rf.becomeFollowerLocked(args.Term)
	} else {
		rf.state = follower
	}
	rf.resetElectionDeadlineLocked()
	reply.Term = rf.currentTerm
	if args.LastIncludedIndex <= rf.commitIndex {
		return
	}
	if args.LastIncludedIndex <= rf.lastLogIndex() &&
		rf.termAt(args.LastIncludedIndex) == args.LastIncludedTerm {
		offset := args.LastIncludedIndex - rf.snapshotIndex
		rf.log = append([]LogEntry{{Term: args.LastIncludedTerm}}, rf.log[offset+1:]...)
	} else {
		rf.log = []LogEntry{{Term: args.LastIncludedTerm}}
	}
	rf.snapshotIndex = args.LastIncludedIndex
	rf.snapshotTerm = args.LastIncludedTerm
	rf.snapshot = append([]byte(nil), args.Data...)
	rf.commitIndex = rf.snapshotIndex
	rf.persist()
	rf.applyReady.Signal()
}

// example code to send a RequestVote RPC to a server.
// server is the index of the target server in rf.peers[].
// expects RPC arguments in args.
// fills in *reply with RPC reply, so caller should
// pass &reply.
// the types of the args and reply passed to Call() must be
// the same as the types of the arguments declared in the
// handler function (including whether they are pointers).
//
// The labrpc package simulates a lossy network, in which servers
// may be unreachable, and in which requests and replies may be lost.
// Call() sends a request and waits for a reply. If a reply arrives
// within a timeout interval, Call() returns true; otherwise
// Call() returns false. Thus Call() may not return for a while.
// A false return can be caused by a dead server, a live server that
// can't be reached, a lost request, or a lost reply.
//
// Call() is guaranteed to return (perhaps after a delay) *except* if the
// handler function on the server side does not return.  Thus there
// is no need to implement your own timeouts around Call().
//
// look at the comments in ../labrpc/labrpc.go for more details.
//
// if you're having trouble getting RPC to work, check that you've
// capitalized all field names in structs passed over RPC, and
// that the caller passes the address of the reply struct with &, not
// the struct itself.
func (rf *Raft) sendRequestVote(server int, args *RequestVoteArgs, reply *RequestVoteReply) bool {
	ok := rf.peers[server].Call("Raft.RequestVote", args, reply)
	return ok
}

func (rf *Raft) sendAppendEntries(server int, args *AppendEntriesArgs, reply *AppendEntriesReply) bool {
	return rf.peers[server].Call("Raft.AppendEntries", args, reply)
}

func (rf *Raft) sendInstallSnapshot(server int, args *InstallSnapshotArgs, reply *InstallSnapshotReply) bool {
	return rf.peers[server].Call("Raft.InstallSnapshot", args, reply)
}

// the service using Raft (e.g. a k/v server) wants to start
// agreement on the next command to be appended to Raft's log. if this
// server isn't the leader, returns false. otherwise start the
// agreement and return immediately. there is no guarantee that this
// command will ever be committed to the Raft log, since the leader
// may fail or lose an election.
//
// the first return value is the index that the command will appear at
// if it's ever committed. the second return value is the current
// term. the third return value is true if this server believes it is
// the leader.
func (rf *Raft) Start(command interface{}) (int, int, bool) {
	rf.mu.Lock()
	if rf.state != leader {
		term := rf.currentTerm
		rf.mu.Unlock()
		return -1, term, false
	}
	term := rf.currentTerm
	rf.log = append(rf.log, LogEntry{Command: command, Term: term})
	rf.persist()
	index := rf.lastLogIndex()
	rf.matchIndex[rf.me] = index
	rf.nextIndex[rf.me] = index + 1
	rf.mu.Unlock()
	rf.replicateAll(false)
	return index, term, true
}

func (rf *Raft) ticker() {
	for {
		rf.mu.Lock()
		now := time.Now()
		if rf.state == leader {
			if now.Sub(rf.lastHeartbeat) >= 100*time.Millisecond {
				rf.lastHeartbeat = now
				rf.mu.Unlock()
				rf.replicateAll(true)
			} else {
				rf.mu.Unlock()
			}
		} else if !now.Before(rf.electionDeadline) {
			term := rf.startElectionLocked()
			rf.mu.Unlock()
			rf.requestVotes(term)
		} else {
			rf.mu.Unlock()
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (rf *Raft) startElectionLocked() int {
	rf.currentTerm++
	rf.state = candidate
	rf.votedFor = rf.me
	rf.votesReceived = 1
	rf.resetElectionDeadlineLocked()
	rf.persist()
	return rf.currentTerm
}

func (rf *Raft) requestVotes(term int) {
	rf.mu.Lock()
	lastLogIndex := rf.lastLogIndex()
	args := &RequestVoteArgs{
		Term:         term,
		CandidateID:  rf.me,
		LastLogIndex: lastLogIndex,
		LastLogTerm:  rf.termAt(lastLogIndex),
	}
	rf.mu.Unlock()
	for peer := range rf.peers {
		if peer == rf.me {
			continue
		}
		go func(server int) {
			var reply RequestVoteReply
			if !rf.sendRequestVote(server, args, &reply) {
				return
			}

			rf.mu.Lock()
			defer rf.mu.Unlock()
			if reply.Term > rf.currentTerm {
				rf.becomeFollowerLocked(reply.Term)
				return
			}
			if rf.state != candidate || rf.currentTerm != term || !reply.VoteGranted {
				return
			}
			rf.votesReceived++
			if rf.votesReceived > len(rf.peers)/2 {
				rf.becomeLeaderLocked()
			}
		}(peer)
	}
}

func (rf *Raft) replicateAll(periodic bool) {
	rf.mu.Lock()
	if rf.state != leader {
		rf.mu.Unlock()
		return
	}
	for peer := range rf.peers {
		// Coalesce Start calls, but never let a delayed RPC suppress a heartbeat.
		if peer != rf.me && (periodic || rf.inFlight[peer] == 0) {
			rf.inFlight[peer]++
			go rf.replicatePeer(peer)
		}
	}
	rf.mu.Unlock()
}

func (rf *Raft) replicatePeer(server int) {
	sentThrough := -1
	defer func() {
		rf.mu.Lock()
		rf.inFlight[server]--
		// Start may have added entries while the last RPC was in flight.
		if rf.state == leader && rf.inFlight[server] == 0 && sentThrough >= 0 &&
			sentThrough < rf.lastLogIndex() && rf.nextIndex[server] <= rf.lastLogIndex() {
			rf.inFlight[server]++
			go rf.replicatePeer(server)
		}
		rf.mu.Unlock()
	}()

	for {
		rf.mu.Lock()
		if rf.state != leader {
			rf.mu.Unlock()
			return
		}
		nextIndex := rf.nextIndex[server]
		if nextIndex <= rf.snapshotIndex {
			args := &InstallSnapshotArgs{
				Term: rf.currentTerm, LeaderID: rf.me,
				LastIncludedIndex: rf.snapshotIndex, LastIncludedTerm: rf.snapshotTerm,
				Data: rf.snapshot,
			}
			term := rf.currentTerm
			rf.mu.Unlock()
			var reply InstallSnapshotReply
			if rf.sendInstallSnapshot(server, args, &reply) {
				rf.mu.Lock()
				if reply.Term > rf.currentTerm {
					rf.becomeFollowerLocked(reply.Term)
					rf.mu.Unlock()
					return
				}
				if rf.state != leader || rf.currentTerm != term || rf.matchIndex[server] >= args.LastIncludedIndex {
					rf.mu.Unlock()
					return
				}
				rf.nextIndex[server] = args.LastIncludedIndex + 1
				rf.matchIndex[server] = args.LastIncludedIndex
				rf.mu.Unlock()
				continue
			}
			return
		}
		entries := append([]LogEntry(nil), rf.log[nextIndex-rf.snapshotIndex:]...)
		sentThrough = rf.lastLogIndex()
		args := &AppendEntriesArgs{
			Term:         rf.currentTerm,
			LeaderID:     rf.me,
			PrevLogIndex: nextIndex - 1,
			PrevLogTerm:  rf.termAt(nextIndex - 1),
			Entries:      entries,
			LeaderCommit: rf.commitIndex,
		}
		term := rf.currentTerm
		rf.mu.Unlock()

		var reply AppendEntriesReply
		if !rf.sendAppendEntries(server, args, &reply) {
			return
		}

		rf.mu.Lock()
		if reply.Term > rf.currentTerm {
			rf.becomeFollowerLocked(reply.Term)
			rf.mu.Unlock()
			return
		}
		if rf.state != leader || rf.currentTerm != term {
			rf.mu.Unlock()
			return
		}
		if reply.Success {
			rf.matchIndex[server] = max(rf.matchIndex[server], args.PrevLogIndex+len(entries))
			rf.nextIndex[server] = rf.matchIndex[server] + 1
			rf.updateCommitIndexLocked()
			rf.mu.Unlock()
			return
		}
		if rf.nextIndex[server] != nextIndex || args.PrevLogIndex <= rf.matchIndex[server] {
			rf.mu.Unlock()
			return
		}
		if reply.XTerm == -1 {
			rf.nextIndex[server] = reply.XIndex
		} else {
			lastIndex := -1
			for i := rf.lastLogIndex(); i > rf.snapshotIndex; i-- {
				if rf.termAt(i) == reply.XTerm {
					lastIndex = i
					break
				}
			}

			if lastIndex >= 0 {
				rf.nextIndex[server] = lastIndex + 1
			} else {
				rf.nextIndex[server] = reply.XIndex
			}
		}
		rf.nextIndex[server] = max(rf.nextIndex[server], rf.matchIndex[server]+1)
		rf.mu.Unlock()
		continue
	}
}

func (rf *Raft) updateCommitIndexLocked() {
	for index := rf.lastLogIndex(); index > rf.commitIndex; index-- {
		if rf.termAt(index) != rf.currentTerm {
			continue
		}
		count := 1
		for peer := range rf.peers {
			if peer != rf.me && rf.matchIndex[peer] >= index {
				count++
			}
		}
		if count > len(rf.peers)/2 {
			rf.commitIndex = index
			rf.applyReady.Signal()
			return
		}
	}
}

func (rf *Raft) applyCommitted() {
	for {
		rf.mu.Lock()
		for rf.lastApplied >= rf.commitIndex {
			rf.applyReady.Wait()
		}
		if rf.lastApplied < rf.snapshotIndex {
			rf.lastApplied = rf.snapshotIndex
			msg := raftapi.ApplyMsg{
				SnapshotValid: true, Snapshot: append([]byte(nil), rf.snapshot...),
				SnapshotIndex: rf.snapshotIndex, SnapshotTerm: rf.snapshotTerm,
			}
			rf.mu.Unlock()
			rf.applyCh <- msg
			continue
		}
		rf.lastApplied++
		msg := raftapi.ApplyMsg{
			CommandValid: true,
			Command:      rf.log[rf.lastApplied-rf.snapshotIndex].Command,
			CommandIndex: rf.lastApplied,
		}
		rf.mu.Unlock()
		rf.applyCh <- msg
	}
}

func (rf *Raft) becomeLeaderLocked() {
	rf.state = leader
	rf.nextIndex = make([]int, len(rf.peers))
	rf.matchIndex = make([]int, len(rf.peers))
	for peer := range rf.peers {
		rf.nextIndex[peer] = rf.lastLogIndex() + 1
	}
	rf.matchIndex[rf.me] = rf.lastLogIndex()
	rf.lastHeartbeat = time.Time{}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (rf *Raft) lastLogIndex() int {
	return rf.snapshotIndex + len(rf.log) - 1
}

func (rf *Raft) termAt(index int) int {
	if index == rf.snapshotIndex {
		return rf.snapshotTerm
	}
	return rf.log[index-rf.snapshotIndex].Term
}

func (rf *Raft) becomeFollowerLocked(term int) {
	termChanged := term != rf.currentTerm
	rf.currentTerm = term
	rf.state = follower
	rf.votedFor = -1
	rf.votesReceived = 0
	rf.resetElectionDeadlineLocked()
	if termChanged {
		rf.persist()
	}
}

func (rf *Raft) resetElectionDeadlineLocked() {
	timeout := 300 + rand.Int63n(200)
	rf.electionDeadline = time.Now().Add(time.Duration(timeout) * time.Millisecond)
}

// the service or tester wants to create a Raft server. the ports
// of all the Raft servers (including this one) are in peers[]. this
// server's port is peers[me]. all the servers' peers[] arrays
// have the same order. persister is a place for this server to
// save its persistent state, and also initially holds the most
// recent saved state, if any. applyCh is a channel on which the
// tester or service expects Raft to send ApplyMsg messages.
// Make() must return quickly, so it should start goroutines
// for any long-running work.
func Make(peers []*labrpc.ClientEnd, me int,
	persister *tester.Persister, applyCh chan raftapi.ApplyMsg) raftapi.Raft {
	rf := &Raft{}
	rf.peers = peers
	rf.persister = persister
	rf.me = me
	rf.votedFor = -1
	rf.state = follower
	rf.log = []LogEntry{{Term: 0}}
	rf.commitIndex = 0
	rf.lastApplied = 0
	rf.applyCh = applyCh
	rf.applyReady = sync.NewCond(&rf.mu)
	rf.inFlight = make([]int, len(peers))
	rf.resetElectionDeadlineLocked()

	// Your initialization code here (3A, 3B, 3C).

	// initialize from state persisted before a crash
	rf.readPersist(persister.ReadRaftState())
	rf.snapshot = persister.ReadSnapshot()
	rf.commitIndex = rf.snapshotIndex
	rf.lastApplied = rf.snapshotIndex

	// start ticker goroutine to start elections
	go rf.ticker()
	go rf.applyCommitted()

	return rf
}
