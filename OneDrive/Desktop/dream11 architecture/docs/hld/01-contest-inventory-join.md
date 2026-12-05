# 01 — Contest Inventory & Join Path

## 1. Problem

At match peaks, Dream11 must keep millions of contests visible and joinable while spots-left updates at sub-second feel, without letting eventual consistency show spots *increasing*, and without overselling capacity.

## 2. Components

| Component | Responsibility |
|-----------|----------------|
| Contest Generation Engine (CGE) | Decide contest mix (fee, spots, prize, type) |
| Contest-Generation service | Persist contests into VoltDB |
| VoltDB | Authoritative contest rows and join capacity |
| Spark Streaming | Stream new/filled contests into Aerospike; expire filled |
| Aerospike | Hot read cache for contest lists / spots-left |
| Contest microservice | Personalized sections; join orchestration |
| Wallet | Hold / capture / release entry fee |
| Team service | Validate team ownership & match eligibility |

## 3. Inventory pipeline

```
CGE → Contest-Generation → VoltDB
                              │
                              ▼
                     Spark Streaming
                              │
                              ▼
                     Aerospike (seeded keys)
                              │
                              ▼
                     Contest API → Clients
```

1. CGE requests creation of contest templates for a match.
2. Contest-Generation writes contests into **VoltDB**.
3. Spark continuously projects open contests into **Aerospike** and removes filled ones so inventory refreshes in real time.
4. Contest API serves personalized sections from Aerospike (cohorts / promotions), not from VoltDB on the hot read path.

## 4. Hot-key & spots-left (key seeding)

**Problem:** ~5M concurrent users hit the same match contest list → single Aerospike key becomes a hotspot. Raising replication factor alone still risks eventual consistency where spots-left appears to *increase*.

**Pattern (public Dream11 approach):**

- Keep Aerospike replication factor modest (e.g. 2).
- **Key seed** contest list keys: `match_contests_1` … `match_contests_10`.
- Spark writes the same payload to all seeds.
- Hash `userId` → sticky seed so a given user always reads the same copy.
- Spots-left for that user is **strictly non-increasing** even if some seeds lag.

Trust rule: **spots may decrease or stay flat; never increase** on the client-facing path.

## 5. Join sequence

```
Client                Contest API           Wallet              VoltDB
  │                       │                   │                   │
  │  join(contest,team)   │                   │                   │
  │──────────────────────►│                   │                   │
  │                       │  hold(entryFee)   │                   │
  │                       │──────────────────►│                   │
  │                       │  holdId           │                   │
  │                       │◄──────────────────│                   │
  │                       │  atomic join / dec spots              │
  │                       │──────────────────────────────────────►│
  │                       │  ok / full                            │
  │                       │◄──────────────────────────────────────│
  │                       │  capture | release                    │
  │                       │──────────────────►│                   │
  │  200 / 409            │                   │                   │
  │◄──────────────────────│                   │                   │
```

### Rules

1. Validate team (correct match, locked composition rules, owned by user).
2. **Wallet hold** before capacity mutation (idempotent `hold_key`).
3. **VoltDB** performs atomic join (decrement spots / insert entry). VoltDB is capacity truth — not Aerospike.
4. Success → **capture** hold; failure / full → **release** hold.
5. Async: Spark/cache path eventually removes filled contests; CGE may open replacements.

## 6. Fast-filling contests

When contests fill near capacity, backend replaces them with new inventory in real time so the app keeps showing joinable contests. Creation rate after toss can produce **millions of contests per match**.

## 7. Deadline / toss lock

After deadline (typically post-toss lock):

- No team edits, no joins.
- One-time extract of teams + contest membership → **S3** for the scoring plane ([02](./02-scoring-leaderboard.md)).

## 8. Failure modes

| Failure | Handling |
|---------|----------|
| Hold OK, VoltDB fail | Release hold; client retries |
| VoltDB OK, capture fail | Outbox/retry capture; join already committed |
| Aerospike stale | Acceptable for browse; join still gated by VoltDB |
| Seed lag | User may see fewer spots than another user; never more than truth allows on join |

## 9. Blueprint interfaces (indicative)

```text
POST /contests/{id}/join   { teamId, idempotencyKey }
POST /wallet/holds         { userId, amount, reason, idempotencyKey }
POST /wallet/holds/{id}/capture
POST /wallet/holds/{id}/release
```

VoltDB logical ops: `TryJoin(contestId, userId, teamId) -> JOINED | FULL | DUPLICATE`
