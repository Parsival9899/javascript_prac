# 02 — Live Scoring & Leaderboard Path

## 1. Problem

After deadline, recompute fantasy points and ranks for millions of contests (including mega-contests with tens of millions of entries) within a **~60s** refresh SLA, then serve top-N / my-rank at very high read QPS.

## 2. Components

| Component | Responsibility |
|-----------|----------------|
| Match feed | Ball / player events |
| Fantasy Point Service (FPS) | Map events → fantasy point deltas |
| Kafka | Durable event bus for points |
| S3 | Post-deadline dump of teams & contest joins (~100s GB class for big matches) |
| Spark Streaming | Score teams, rank contests, write leaderboard views |
| Cassandra | Durable leaderboard views (write-optimized, pointed reads) |
| Local Redis | Per-app-host cache of latest immutable snapshot |
| Leaderboard API | top-N, my rank, surrounding ranks |

## 3. Pipeline

```
Match feed → Fantasy Point Service → Kafka
                                      │
Post-deadline dump → S3 ──────────────┤
                                      ▼
                              Spark Streaming
                               (score + rank
                                + salting)
                                      │
                                      ▼
                                 Cassandra
                                      │
                    Leaderboard API + local Redis → Clients
```

### Steps

1. **FPS** consumes official events, computes player fantasy points, publishes to **Kafka**.
2. Precomputed **team + contest membership** sits on **S3** (exported once at deadline from OLTP).
3. **Spark** joins point state with team compositions, applies captain/VC multipliers, aggregates team totals per contest.
4. Per contest: sort and apply **competitive ranking**.
5. Bulk-write views to **Cassandra**.
6. **Leaderboard API** serves pointed queries; **local Redis** caches the current snapshot and is replaced when a new cycle completes.

## 4. Mega-contest salting

A single contest with ~20M entries cannot safely live in one Spark partition (memory / GC / skew).

**Pattern:**

1. Salt mega-contest rows across partitions (`contestId + salt`).
2. Rank within each salt partition.
3. Take top-N per partition (e.g. top 2000).
4. Merge partition tops → global top-N for the contest.
5. Persist merged view to Cassandra / Leaderboard service.

Same idea applies when multiple large contests share a cluster: isolate heavy keys so one contest cannot starve others.

## 5. Cassandra modeling principles

Designed for:

- High write throughput from Spark
- Pointed reads (partition key identifies contest + view type)
- Tunable consistency / multi-master style availability

Example view families (logical):

| View | Partition idea | Use |
|------|----------------|-----|
| `lb_top` | `(contest_id, cycle)` | Top N ranks |
| `lb_user` | `(contest_id, user_id)` | My rank & points |
| `lb_nearby` | `(contest_id, rank_bucket)` | Surrounding ranks |

Exact schemas are blueprint-level; tune for Spark bulk writers.

## 6. Local Redis (not central)

Central Redis historically hotspot / uneven key zones under this workload. Because each scoring cycle produces a **new immutable snapshot**:

- Run **Redis on each Leaderboard API host**
- Cache pointed responses for the active `cycle_id`
- On new cycle: swap / flush and refill
- Cuts Cassandra read load and removes a shared cache SPOF

## 7. SLA & operations

| Concern | Approach |
|---------|----------|
| 60s refresh | Scale Spark executors with match concurrency forecast |
| Parallel matches | Isolate heavy contests; avoid co-locating multiple megas poorly |
| Feed delay | Leaderboard shows last good cycle; monitor lag from Kafka watermark |
| Final settlement | Freeze final cycle → emit settlement events to Wallet |

## 8. Blueprint interfaces (indicative)

```text
GET /matches/{matchId}/contests/{contestId}/leaderboard?view=top&limit=50
GET /matches/{matchId}/contests/{contestId}/leaderboard/me
GET /matches/{matchId}/contests/{contestId}/leaderboard/nearby
```

Internal: Spark job writes `LeaderboardCycle{ contestId, cycleId, generatedAt, rows[] }`.
