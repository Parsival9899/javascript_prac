# Dream11 — Full Architecture (Ek Nazar Mein)

Yeh **ek combined HLD** hai — contest, scoring, wallet, edge sab ek saath.

**Master diagram:** [00-full-architecture.png](../../diagrams/go-diagrams/00-full-architecture.png)

---

## Poora system kaise chalta hai

```
Client → CDN → API Gateway
                    │
     ┌──────────────┼──────────────┬──────────────┐
     ▼              ▼              ▼              ▼
 User/Auth    Contest/Team    Leaderboard      Wallet
     │              │              ▲              │
     │         VoltDB join         │         Ledger DB
     │              │              │              │
     │         Aerospike      Cassandra      Payment GW
     │         (browse)       + Redis             │
     │              │              ▲           Outbox → Events
     │              ▼              │
     │         S3 dump ──► Spark score+salt
     │                         ▲
 Match Feed → Fantasy Point → Kafka
```

### 5 layers (diagram groups)

| # | Layer | Kaam |
|---|--------|------|
| 1 | **Edge** | Client, CDN, API Gateway, Match Feed, Payment GW |
| 2 | **Domain services** | Auth, Match, Team, Contest, CGE, Fantasy Point, Leaderboard, Wallet |
| 3 | **Contest inventory & join** | CGE → VoltDB → Spark cache → Aerospike; join = VoltDB + Wallet hold |
| 4 | **Live scoring & leaderboard** | Feed → FPS → Kafka + S3 → Spark (salting) → Cassandra → API + local Redis |
| 5 | **Wallet & ledger** | Holds/capture, ledger, outbox, settlement events, PGW |

### Teen “truth”

| Cheez | Source of truth |
|-------|-----------------|
| Contest seats / join | **VoltDB** |
| Money | **Wallet ledger** |
| Browse spots-left UX | **Aerospike** (seeded keys; eventually consistent) |
| Ranks | **Cassandra** (Spark cycles; local Redis cache) |

### Match lifecycle (short)

1. **Pre-match:** CGE fills contests → users create teams → join (hold money → VoltDB → capture).  
2. **Deadline:** freeze teams/joins → dump to **S3**.  
3. **Live:** ball events → points → Spark ranks (~60s) → leaderboard.  
4. **End:** final ranks → settlement events → Wallet payouts.

---

## Detail docs (agar deep dive chahiye)

- [00-overview.md](./00-overview.md)
- [01-contest-inventory-join.md](./01-contest-inventory-join.md)
- [02-scoring-leaderboard.md](./02-scoring-leaderboard.md)
- [03-wallet-ledger.md](./03-wallet-ledger.md)

## Other diagrams

- [01-system-containers.png](../../diagrams/go-diagrams/01-system-containers.png)
- [02-contest-inventory-join.png](../../diagrams/go-diagrams/02-contest-inventory-join.png)
- [03-scoring-leaderboard.png](../../diagrams/go-diagrams/03-scoring-leaderboard.png)
- [04-wallet-ledger.png](../../diagrams/go-diagrams/04-wallet-ledger.png)
