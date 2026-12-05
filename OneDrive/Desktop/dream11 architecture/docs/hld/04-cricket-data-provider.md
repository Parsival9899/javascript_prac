# 04 — Cricket Data Provider Analysis

**Goal:** Choose the live cricket feed that powers `Match Feed → Fantasy Point Service → Kafka` in the Dream11 HLD.

**Verdict (short):**

| Stage | Provider |
|-------|----------|
| **MVP / early production (India cricket)** | **Entity Sport Pro** (IPL included) |
| **Dream11-class / scale / integrity** | **Sportradar** (primary) |
| **Architecture rule** | Provider **adapter**; compute **your own** fantasy points from ball events |

Interactive comparison: open the Cursor canvas `cricket-data-provider.canvas.tsx`.

---

## 1. What the HLD actually needs from a provider

Your Fantasy Point Service does **not** need a “scorecard website API.” It needs:

| Need | Why |
|------|-----|
| Ball-by-ball / play-by-play events | Recompute points every ball for leaderboards (~60s SLA) |
| Stable player & team IDs | Map to your Team / Lineup / Contest stores |
| Confirmed lineups / impact players | Pre-toss team creation + lock |
| Match schedule + status (live, innings break, result) | Contests, deadline, settlement triggers |
| Low latency push (WebSocket / webhook) | Polling alone is risky at fantasy scale |
| Correction / revision events | Undo wrong ball, revised dismissal — money depends on this |
| Historical + season stats (nice) | Player credits, research UX |

**Do not** treat vendor “fantasy points” as source of truth long-term. Dream11-style products own the scoring rubric (runs, wickets, catch, captain 2×, etc.). Use vendor events → **your** point engine.

---

## 2. Contenders

### A. Sportradar — production / Dream11-aligned

**Who:** Global sports data + integrity company. Cricket API with schedules, lineups, match summary/timeline, ball-by-ball detail, coverage levels (post / core / advanced), fielding / shot-type data on higher tiers.

**Public India signal:** Sportradar leadership has publicly named **Dream11** (and 11Wickets, FanCode, etc.) among companies they work with on data / integrity in India. Treat that as strong directional evidence, not a contract dump.

**Pros**
- Enterprise latency, monitoring, multi-mode cricket delivery  
- Official / rights-backed relationships (e.g. ICC-related official feeds on upgraded datasets; India league relationships discussed in press)  
- Integrity services (match-fixing monitoring) — important for paid fantasy trust  
- Multi-sport if you expand beyond cricket  
- Fits “authentic Dream11-scale” ops story  

**Cons**
- No public sticker price — sales cycle, custom contract, expensive  
- Heavier onboarding than self-serve cricket APIs  
- Overkill for a weekend prototype  

**Fit score for your HLD:** **9/10** (end state)

---

### B. Entity Sport — best build / MVP path

**Who:** Cricket-first API used widely by India live-score and fantasy builders. Endpoints for schedule, live score, roster, players, competitions, match WS, **Fantasy Points API**.

**Published pricing (indicative, check current site):**

| Plan | ~Price | Coverage highlight |
|------|--------|--------------------|
| Starter | ~$150/mo | Internationals (Test/ODI/T20I) — **no IPL** |
| Pro | ~$250/mo | + Domestic T20s including **IPL**, BBL, PSL, … |
| Elite | ~$450/mo | + First Class / List A |

**Pros**
- Built for fantasy cricket (points API, ball-by-ball, India-centric coverage)  
- Transparent pricing; free trial  
- Fast to integrate for Contest + FPS path  
- IPL on Pro — mandatory for India fantasy MVP  

**Cons**
- Not the same enterprise/integrity posture as Sportradar  
- Confirm WebSocket SLA, correction handling, and **commercial rights** for real-money contests in contract  
- Multi-sport weaker than Sportradar  

**Fit score for your HLD:** **8/10** (phase 1)

#### Why Entity Sport **Pro** only (not Starter, not Elite)

| Plan | ~Price | What you get | Problem for Dream11-like app |
|------|--------|--------------|------------------------------|
| **Starter** | ~$150/mo | Internationals only (Test/ODI/T20I) | **No IPL** — useless as the main India fantasy product |
| **Pro** | ~$250/mo | Internationals + domestic T20s (**IPL**, BBL, PSL, …) + fantasy points API | **Sweet spot** — IPL is the traffic/revenue driver |
| **Elite** | ~$450/mo | Pro + First Class / List A | Extra formats you don’t need for v1 fantasy contests |

**Pro = cheapest plan that includes IPL.** Starter is cheaper but missing the league that matters; Elite is broader domestic coverage you can skip at MVP.

#### Why Entity for now — not “Entity forever”

Use Entity Pro **to build**, because:

1. **IPL on a public price** — no months-long Sportradar sales cycle  
2. **Fantasy-oriented APIs** — live ball data + fantasy points to bootstrap Fantasy Point Service  
3. **Fits the HLD path** — Match Feed → FPS → Kafka without enterprise procurement first  

**Not** because it is better than Sportradar at Dream11 scale. Sportradar wins later on latency, rights/integrity, and ops; Entity Pro wins on **speed + IPL + budget** for phase 1.

**One-line:** don’t buy Starter (no IPL) and don’t pay Elite yet (overkill) — Pro is the minimum viable cricket feed for an India fantasy architecture.

---

### C. Roanuz Cricket API — fantasy credits specialist

**Who:** Fantasy-oriented APIs: player **credit values**, fantasy match points, editors, push APIs. Fantasy Silver/Gold ~$220–$275/mo (public pages); also INR package pricing.

**Pros**
- Ready-made credits + points reduce product work  
- Useful if credits algorithm is not your differentiator  

**Cons**
- Less “official Dream11 stack” signal than Sportradar  
- Paying for their fantasy maths can lock you into their rubric  
- Still need legal/rights clarity for IPL commercial use  

**Fit score:** **6.5/10** (optional add-on, not primary long-term feed)

---

### D. CricketData.org (CricAPI lineage) — prototype only

**Pros:** Cheap / free tiers, easy experiments.  
**Cons:** Free data often delayed; not settlement-grade; fantasy not production-ready.  
**Fit score:** **3/10** for Dream11 HLD production path.

---

### E. Stats Perform (Opta) — enterprise analytics / media

**Pros:** Deep stats, multi-sport, brand trust.  
**Cons:** Enterprise-only quotes; cricket-fantasy India GTM usually secondary to Sportradar/Entity.  
**Fit score:** **7/10** only if you already buy Opta for media/analytics.

---

## 3. Head-to-head (what matters for you)

| Criterion | Winner | Why |
|-----------|--------|-----|
| Closest to Dream11 public stack | **Sportradar** | Named in India customer discussions; integrity + live data |
| Fastest / cheapest to ship IPL fantasy | **Entity Sport Pro** | ~$250/mo, fantasy-oriented APIs |
| Latency & push at scale | **Sportradar** | Enterprise streaming / redundancy story |
| Own scoring engine flexibility | Tie (both OK) | Prefer raw events over vendor fantasy points |
| Integrity / dispute posture | **Sportradar** | Integrity is a product line |
| Multi-sport roadmap | **Sportradar** | Schema across sports |
| Learning / demo app | CricketData.org | Cost only |

---

## 4. Architecture recommendation (how to buy without lock-in)

```
Provider A (primary) ──┐
                       ├──► Feed Adapter ──► Normalized BallEvent ──► Fantasy Point Service ──► Kafka
Provider B (standby) ──┘         │
                                 └── Lineup / Schedule sync ──► Match Service
```

**Contract rules**
1. License **events**, not only precomputed fantasy points.  
2. Require **correction** channel (ball voided / wicket revised).  
3. Document max lag SLOs (e.g. p95 event delay).  
4. Keep internal `provider_player_id` mapping table.  
5. Settlement uses **your** final point cycle, not a vendor scorecard scrape.

This matches the HLD: FPS is the boundary; Spark never talks to the vendor directly.

---

## 5. Phased decision

### Phase 1 — Build the platform (now)
- **Buy: Entity Sport Pro** (IPL + internationals)  
- Implement adapter + own points engine  
- Load-test push → Kafka → Spark path on a live IPL/international match  

### Phase 2 — Soft launch
- Keep Entity; add monitoring for missed balls / corrections  
- Optional: Roanuz **only** for credit suggestions if product needs it  

### Phase 3 — Scale / paid contests at seriousness
- **Primary: Sportradar** enterprise cricket + discuss integrity  
- Optionally retain Entity as warm standby / secondary validation feed  
- Legal review of data rights for paid fantasy in operating jurisdictions  

---

## 6. Confidence & caveats

| Claim | Confidence |
|-------|------------|
| Sportradar is a credible Dream11-class / historically associated feed | **~75–85%** (press / industry statements; contracts change) |
| Entity Sport is the practical India fantasy MVP feed | **~85%** (product fit + public pricing/coverage) |
| Exact Dream11 current exclusive provider mix | **Unknown** (not fully public) |
| You can run real-money contests on any cheap API without rights review | **False** — get counsel |

---

## 7. Bottom line

- **If you ask “what should we use to build this architecture now?”** → **Entity Sport Pro**.  
- **If you ask “what matches Dream11-grade production?”** → **Sportradar**.  
- **Smart path:** Entity to build → Sportradar to scale, behind one adapter so the HLD does not change.
