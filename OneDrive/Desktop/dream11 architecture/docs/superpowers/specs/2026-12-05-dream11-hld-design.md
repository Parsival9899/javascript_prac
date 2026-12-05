# Dream11 HLD Design Spec

**Date:** 2026-12-05  
**Status:** Draft for user review  
**Audience:** Engineering blueprint  
**Fidelity:** Faithful to Dream11 public stack (VoltDB, Aerospike, Kafka, Spark, Cassandra, local Redis, AWS)  
**Scope:** Core match path + wallet/ledger deep-dive  
**Diagrams:** blushft/go-diagrams (layered pack)

## Decisions locked with stakeholder

| Decision | Choice |
|----------|--------|
| Deliverable type | Engineering blueprint (not interview-only / not slides-only) |
| Stack fidelity | A — published Dream11 technologies |
| Scope | Core match path + wallet deep-dive |
| Doc shape | Layered HLD pack + 3–4 go-diagrams |

## Design summary

See approved sections embodied in:

- `docs/hld/00-overview.md`
- `docs/hld/01-contest-inventory-join.md`
- `docs/hld/02-scoring-leaderboard.md`
- `docs/hld/03-wallet-ledger.md`
- `diagrams/cmd/generate` (go-diagrams)

### System context

Fantasy sports at IPL-class scale: teams, contests, live points/leaderboards, wallet settlement. Non-goals: full KYC product, CRM, proprietary CGE ML.

### Containers

Edge API → User/Auth, Match, Team, Contest, CGE/Contest-Gen, Fantasy Point, Leaderboard, Wallet, Notification. Data plane: VoltDB, Aerospike (seeded keys), Kafka, Spark, S3, Cassandra, local Redis, relational ledger.

### Contest path

CGE → VoltDB → Spark → Aerospike; joins hold wallet → atomic VoltDB join → capture/release; deadline dump to S3.

### Scoring path

Feed → FPS → Kafka → Spark (+ S3, salting) → Cassandra → Leaderboard API + local Redis; ~60s SLA.

### Wallet path

Append-only ledger; holds/capture/release; idempotent deposit/payout; outbox; isolated from Aerospike/Spark.

## Out of scope for this spec

- LLD / table DDLs beyond indicative views
- Running production clusters
- Implementing microservices (next: implementation plan if requested)

## Review checklist

- [ ] HLD docs match intended authenticity
- [ ] go-diagrams render and match narrative
- [ ] Wallet failure matrix acceptable
- [ ] Ready for implementation planning (optional)
