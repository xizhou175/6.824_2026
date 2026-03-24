# MIT 6.5840 (formerly 6.824) - Distributed Systems (Spring 2026)

Course website: https://pdos.csail.mit.edu/6.824/schedule.html

## Lecture Videos (Spring 2020 recordings)

YouTube Playlist: https://www.youtube.com/playlist?list=PLrw6a1wE39_tb2fErI4-WkMbsvGQk9_UB

| # | Lecture | YouTube Link |
|---|---------|-------------|
| 1 | Introduction | https://www.youtube.com/watch?v=cQP8WApzIQQ |
| 2 | RPC and Threads | https://www.youtube.com/watch?v=gA4YXUJX7t8 |
| 3 | GFS | https://www.youtube.com/watch?v=EpIgvowZr00 |
| 4 | Primary-Backup Replication | https://www.youtube.com/watch?v=M_teob23ZzY |
| 5 | Go, Threads, and Raft | https://www.youtube.com/watch?v=UzzcUS2OHqo |
| 6 | Fault Tolerance: Raft (1) | https://www.youtube.com/watch?v=64Zp3tzNbpE |
| 7 | Fault Tolerance: Raft (2) | https://www.youtube.com/watch?v=4r8Mz3MMivY |
| 8 | Zookeeper | https://www.youtube.com/watch?v=pbmyrNjzdDk |
| 9 | More Replication, CRAQ | https://www.youtube.com/watch?v=IXHzbCuADt0 |
| 10 | Cloud Replicated DB, Aurora | https://www.youtube.com/watch?v=jJSh54J1s5o |
| 11 | Cache Consistency: Frangipani | https://www.youtube.com/watch?v=-pKNCjUhPjQ |
| 12 | Distributed Transactions | https://www.youtube.com/watch?v=aDp99WDIM_4 |
| 13 | Spanner | https://www.youtube.com/watch?v=4eW5SWBi7vs |
| 14 | Optimistic Concurrency Control | https://www.youtube.com/watch?v=Cw6Nj2evjSs |
| 15 | Big Data: Spark | https://www.youtube.com/watch?v=mzIoSW-cInA |
| 16 | Cache Consistency: Memcached at Facebook | https://www.youtube.com/watch?v=Myp8z0ybdzM |
| 17 | COPS, Causal Consistency | https://www.youtube.com/watch?v=fR_NB714EAI |
| 18 | Fork Consistency, Certificate Transparency | https://www.youtube.com/watch?v=UKdLJ7-0iFM |
| 19 | Bitcoin | https://www.youtube.com/watch?v=K_euhRou98Y |
| 20 | Blockstack | https://www.youtube.com/watch?v=XvXK_vZ0BNw |

Note: The 2026 course covers some different/updated topics (Paxos, Go patterns, Chain Replication, FaRM, Ray, SUNDR, BFT) not in the 2020 videos.

## Labs (Spring 2026)

| Lab | Topic | Description |
|-----|-------|-------------|
| 1 | MapReduce | Build a distributed MapReduce system |
| 2 | KV Server | Single-machine KV server with at-most-once semantics |
| 3 | Raft | Implement Raft consensus (leader election, log replication, persistence, snapshots) |
| 4 | KV Raft | Fault-tolerant KV service using Raft |
| 5 | Sharded KV | Sharded key/value service with shard migration |

## Folder Structure

```
MIT-6.824/
  README.md           - This file
  lecture-notes/       - Downloaded lecture notes (.txt) from Spring 2026
  labs/                - Lab instructions (markdown)
  transcripts/         - YouTube video transcripts (.vtt) from Spring 2020
```

## Key Papers

- MapReduce (2004)
- GFS (2003)
- Paxos Made Simple
- Raft Extended
- ZooKeeper (2010)
- Spanner (2012)
- Chain Replication (2004)
- FaRM (2015)
- IronFleet (2015)
- Memcached at Facebook (2013)
- Ray (2021)
- SUNDR (2004)
- Bitcoin (2008)
- Practical BFT (1999)
