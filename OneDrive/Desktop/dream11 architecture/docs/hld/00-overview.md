# 00 — System Overview (HLD)

## 1. Purpose

Blueprint for a Dream11-class fantasy sports platform: create teams, join contests at IPL-scale concurrency, receive live fantasy points and leaderboards, and settle money through a strongly consistent wallet.

## 2. Actors

| Actor | Intent |
|-------|--------|
| Mobile / web client | Browse contests, create teams, join, view leaderboard, deposit/withdraw |
| Contest ops / CGE | Configure and generate contest inventory per match |
| Match feed provider | Ball-by-ball / player events |
| Payment gateway | Deposits and withdrawals |

## 3. Scale targets (public Dream11 order-of-magnitude)

| Metric | Target |
|--------|--------|
| Concurrent users (post-toss) | ~5–5.5M |
| Edge RPM | 100M+ |
| Contests per match | 1M+ |
| Mega-contest size | up to ~20M entries |
| Leaderboard refresh SLA | ~60 seconds |
| Microservices | 100+ |
| Peak compute | 30K+ resources (match events) |

## 4. Architectural principles

1. **Control of money ≠ control of inventory cache** — VoltDB + ledger are authoritative for joins and cash; Aerospike is a read-optimized contest inventory cache.
2. **Pre-deadline transactional; post-deadline analytical** — after deadline, dump teams/joins to S3 and score in Spark.
3. **Hot-key awareness** — key seeding for contest lists; salting for mega-contest ranking.
4. **Local read cache for immutable snapshots** — local Redis on leaderboard app hosts, not a central Redis hotspot.
5. **Idempotent money** — every wallet mutation keyed for at-least-once consumers.

## 5. Container map

```
Clients
   │
   ▼
CDN / DNS → Edge API Gateway (auth, rate limit, routing)
   │
   ├── User / Auth ──────────────► Relational DB
   ├── Match / Lineup ───────────► Relational DB + cache
   ├── Team Service ─────────────► Relational DB (pre-deadline)
   ├── Contest Service ──────────► VoltDB (join truth) + Aerospike (read)
   ├── Contest Generation / CGE ─► VoltDB
   ├── Fantasy Point Service ────► Kafka
   ├── Leaderboard API ──────────► Cassandra + local Redis
   ├── Wallet / Ledger ──────────► Relational ledger + outbox
   └── Notification ─────────────► Queue

Async / data plane:
  VoltDB ──► Spark Streaming ──► Aerospike (contest cache refresh)
  Match feed ──► FPS ──► Kafka ──► Spark Streaming ──► Cassandra
  Post-deadline dump ──► S3 ──► Spark (scoring input)
```

## 6. Non-goals

- Full KYC / compliance product design
- Marketing, CRM, referral microservices
- Proprietary CGE ML model internals
- Exact Dream11 proprietary schemas or code

## 7. Related docs

- [01 — Contest inventory & join](./01-contest-inventory-join.md)
- [02 — Scoring & leaderboard](./02-scoring-leaderboard.md)
- [03 — Wallet & ledger](./03-wallet-ledger.md)
