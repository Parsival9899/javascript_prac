# Dream11 Architecture — HLD Document

**Type:** Engineering high-level design (reconstructed from public Dream11 engineering posts / AWS talks)  
**Fidelity:** Core contest + scoring ≈ strongly aligned with public material; wallet detail is blueprint-level  
**Master diagram:** [`diagrams/go-diagrams/00-full-architecture.png`](diagrams/go-diagrams/00-full-architecture.png)

---

## 1. What this system does

Fantasy sports at IPL-class scale:

1. User creates a fantasy team for a match  
2. Joins contests (including mega-contests)  
3. Gets live fantasy points and leaderboard ranks during the match  
4. Receives winnings via wallet after settlement  

### Target scale (public order-of-magnitude)

| Metric | Approximate |
|--------|-------------|
| Concurrent users (post-toss) | 5–5.5M |
| Edge RPM | 100M+ |
| Contests per match | 1M+ |
| Mega-contest size | up to ~20M entries |
| Leaderboard refresh | ~60 seconds |
| Microservices | 100+ |

---

## 2. Full architecture (one picture)

Open this first:

**→ [`diagrams/go-diagrams/00-full-architecture.png`](diagrams/go-diagrams/00-full-architecture.png)**

### Layers in that diagram

| Layer | Components | Role |
|-------|------------|------|
| **1. Edge** | Client, CDN, API Gateway, Match Feed, Payment GW | Entry, routing, external feeds/payments |
| **2. Domain services** | User/Auth, Match, Team, Contest, CGE, Fantasy Point, Leaderboard, Wallet | Business APIs |
| **3. Contest inventory & join** | VoltDB, Spark (cache), Aerospike | Create/serve contests; atomic joins |
| **4. Live scoring & leaderboard** | Kafka, S3, Spark (score+salt), Cassandra, local Redis | Points → ranks → serve |
| **5. Wallet & ledger** | Ledger DB, Outbox, Events (Kafka/SQS) | Money holds, captures, payouts |

### End-to-end flow (text)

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

### Sources of truth

| Concern | Truth store |
|---------|-------------|
| Contest capacity / join | **VoltDB** |
| Money | **Wallet ledger** |
| Contest list / spots-left (UX) | **Aerospike** (seeded keys; eventually consistent) |
| Ranks | **Cassandra** (+ local Redis cache) |

---

## 3. Contest inventory & join

**Detail doc:** [`docs/hld/01-contest-inventory-join.md`](docs/hld/01-contest-inventory-join.md)  
**Diagram:** [`diagrams/go-diagrams/02-contest-inventory-join.png`](diagrams/go-diagrams/02-contest-inventory-join.png)

1. **CGE / Contest-Gen** creates contests → **VoltDB**  
2. **Spark** projects open contests into **Aerospike**; removes filled ones  
3. Clients browse via Contest API → Aerospike  
4. **Key seeding** (`match_contests_1…_10`): sticky per `userId` so spots-left never appears to *increase*  
5. **Join:** Wallet **hold** → VoltDB atomic join → **capture** or **release**  
6. After deadline: dump teams + joins → **S3** for scoring  

---

## 4. Live scoring & leaderboard

**Detail doc:** [`docs/hld/02-scoring-leaderboard.md`](docs/hld/02-scoring-leaderboard.md)  
**Diagram:** [`diagrams/go-diagrams/03-scoring-leaderboard.png`](diagrams/go-diagrams/03-scoring-leaderboard.png)

1. Match feed → **Fantasy Point Service** → **Kafka**  
2. Spark joins Kafka points with **S3** team/contest dump  
3. Score teams, rank contests; **salt** mega-contests across partitions, merge top-N  
4. Bulk write views → **Cassandra**  
5. **Leaderboard API** + **local Redis** on app hosts serve top-N / my-rank  
6. Target refresh SLA ≈ **60 seconds**  

---

## 5. Wallet & ledger

**Detail doc:** [`docs/hld/03-wallet-ledger.md`](docs/hld/03-wallet-ledger.md)  
**Diagram:** [`diagrams/go-diagrams/04-wallet-ledger.png`](diagrams/go-diagrams/04-wallet-ledger.png)

> Blueprint-level (not published Dream11 internals). Required for a complete fantasy HLD.

- Accounts: cash / winnings / bonus  
- Append-only **ledger**; **holds** on join; capture/release with VoltDB  
- Deposit via Payment GW (idempotent webhooks)  
- Settlement: final ranks → payout credits (idempotent per contest+user+version)  
- **Outbox** → events bus for reliable side effects  

Money never depends on Aerospike or Spark for correctness.

---

## 6. Match lifecycle

1. **Pre-match:** generate contests → create teams → join (hold → VoltDB → capture)  
2. **Deadline / toss lock:** no edits/joins → S3 dump  
3. **Live:** events → points → Spark ranks → leaderboard  
4. **End:** freeze ranks → settlement → wallet payouts  

---

## 7. Document & diagram index

| Artifact | Path |
|----------|------|
| **This document** | `ARCHITECTURE.md` |
| Combined short view | [`docs/hld/FULL-ARCHITECTURE.md`](docs/hld/FULL-ARCHITECTURE.md) |
| Overview | [`docs/hld/00-overview.md`](docs/hld/00-overview.md) |
| Contest / join | [`docs/hld/01-contest-inventory-join.md`](docs/hld/01-contest-inventory-join.md) |
| Scoring / LB | [`docs/hld/02-scoring-leaderboard.md`](docs/hld/02-scoring-leaderboard.md) |
| Wallet | [`docs/hld/03-wallet-ledger.md`](docs/hld/03-wallet-ledger.md) |
| Design decisions | [`docs/superpowers/specs/2026-12-05-dream11-hld-design.md`](docs/superpowers/specs/2026-12-05-dream11-hld-design.md) |
| **Full architecture PNG** | [`diagrams/go-diagrams/00-full-architecture.png`](diagrams/go-diagrams/00-full-architecture.png) |
| System containers PNG | [`diagrams/go-diagrams/01-system-containers.png`](diagrams/go-diagrams/01-system-containers.png) |
| Contest path PNG | [`diagrams/go-diagrams/02-contest-inventory-join.png`](diagrams/go-diagrams/02-contest-inventory-join.png) |
| Scoring path PNG | [`diagrams/go-diagrams/03-scoring-leaderboard.png`](diagrams/go-diagrams/03-scoring-leaderboard.png) |
| Wallet path PNG | [`diagrams/go-diagrams/04-wallet-ledger.png`](diagrams/go-diagrams/04-wallet-ledger.png) |
| Diagram generator | [`diagrams/`](diagrams/) (`go run ./cmd/generate` then `.\render.ps1`) |

---

## 8. Cricket data provider

**Detail:** [`docs/hld/04-cricket-data-provider.md`](docs/hld/04-cricket-data-provider.md)

| Stage | Provider |
|-------|----------|
| Build / MVP (IPL) | **Entity Sport Pro** (not Starter — no IPL; not Elite — overkill for v1) |
| Dream11-class production | **Sportradar** |
| Rule | Adapter + **your own** fantasy points from ball events |

Why Pro: cheapest Entity plan with **IPL**. Why Entity first: fast/cheap to ship; graduate to Sportradar for scale/integrity. Full rationale: [`docs/hld/04-cricket-data-provider.md`](docs/hld/04-cricket-data-provider.md) § “Why Entity Sport Pro only”.

---

## 9. Authenticity note

This is a **reconstructed public HLD**, not an internal Dream11 document.

- Contest Aerospike key-seeding, Spark + Cassandra leaderboards, local Redis, Kafka/S3/salting: **high confidence** from public sources  
- Exact microservice boundaries and wallet internals: **inferred blueprint**
