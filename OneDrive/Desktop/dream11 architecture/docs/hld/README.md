# Dream11 Architecture — HLD Pack

Reconstructed **high-level design** grounded in Dream11’s public engineering posts and AWS talks. This is an engineering blueprint, not leaked internal source.

## Scope

- Core match path: contests, teams, joins, live scoring, leaderboards
- Wallet / ledger deep-dive (holds, capture, settlement)
- Faithful published stack: VoltDB, Aerospike, Kafka, Spark Streaming, Cassandra, local Redis, AWS

## Start here

| Doc / diagram | Contents |
|---------------|----------|
| **[ARCHITECTURE.md](../../ARCHITECTURE.md)** | Main architecture document + all links |
| **[FULL-ARCHITECTURE.md](./FULL-ARCHITECTURE.md)** | Short combined view |
| **[00-full-architecture.png](../../diagrams/go-diagrams/00-full-architecture.png)** | Combined go-diagram |

## Documents

| Doc | Contents |
|-----|----------|
| [00-overview.md](./00-overview.md) | Context, scale, container map, non-goals |
| [01-contest-inventory-join.md](./01-contest-inventory-join.md) | CGE → VoltDB → Spark → Aerospike; join + wallet hold |
| [02-scoring-leaderboard.md](./02-scoring-leaderboard.md) | Feed → FPS → Kafka → Spark (salting) → Cassandra → local Redis |
| [03-wallet-ledger.md](./03-wallet-ledger.md) | Accounts, ledger, holds, settlement, failure rules |
| [04-cricket-data-provider.md](./04-cricket-data-provider.md) | Cricket feed vendor analysis (Entity vs Sportradar) |

## Diagrams (go-diagrams)

Source: [`diagrams/`](../../diagrams/). Generate:

```bash
cd diagrams
go run ./cmd/generate
# then, from each output folder:
dot -Tpng go-diagrams/<name>.dot -o <name>.png
```

| Diagram | DOT / PNG |
|---------|-----------|
| System containers | [`01-system-containers.png`](../../diagrams/go-diagrams/01-system-containers.png) |
| Contest inventory & join | [`02-contest-inventory-join.png`](../../diagrams/go-diagrams/02-contest-inventory-join.png) |
| Scoring & leaderboard | [`03-scoring-leaderboard.png`](../../diagrams/go-diagrams/03-scoring-leaderboard.png) |
| Wallet & ledger | [`04-wallet-ledger.png`](../../diagrams/go-diagrams/04-wallet-ledger.png) |

## Sources (public)

- Dream11 Tech: personalized contests / Aerospike key seeding
- Dream11 Tech: Leaderboard (Spark + Cassandra + local Redis)
- Dream11 Tech: scale-in / scale-out (concurrency, RPM)
- AWS re:Invent style talks: Spark salting for mega-contests, S3 dump post-deadline
