[![Go Reference](https://pkg.go.dev/badge/github.com/ibali999/go-mtls-zerolock-sync.svg)](https://pkg.go.dev/github.com/ibali999/go-mtls-zerolock-sync)

# `go-mtls-zerolock-sync` — Zero-Lock Differential SQL Replication over Mutual TLS 1.3 (`ECDSA-P256`)

**Author:** [Eng. Ibrahim Ali Al-Saeedi (المهندس إبراهيم علي السعيدي)](https://alsaeedisoft.com/ibrahim-alsaeedi/) — *Principal Distributed Systems & Cloud/Mobile Software Architect · Founder of [Al-Saeedi Soft](https://alsaeedisoft.com/) & Owner of MedSoft Software*  
**Companion Monograph:** [Paper 01 — Zero-Lock Differential Synchronization Over Legacy SQL Server Using Mutual TLS 1.3 & Hardware-Bound Windows DPAPI](https://alsaeedisoft.com/engineering/mtls-zero-lock-sync/)

---

## Architectural Problem & Engineering Guarantees

High-throughput pharmaceutical warehouse ERPs running on legacy on-premise SQL Server databases cannot tolerate shared/exclusive table lock contention (`LCK_M_S` / `LCK_M_IX`) or inbound firewall port forwarding.

This reference Go 1.23 implementation isolates the core cryptographic and watermark cursor primitives behind the **Nabdh Warehouses Cloud (`منصة نبض المذاخر`)** replication protocol:

| Metric / Property | Measured Production Result | Mechanism |
| :--- | :--- | :--- |
| **Host Table Lock Contention** | **`0.0%`** (`< 4 ms` slice execution) | Monotonic `rowversion / LSN` watermark micro-batches (`READ UNCOMMITTED / SNAPSHOT` cursor slicing) |
| **Transport & Edge Identity** | **Mutual TLS 1.3 (`ECDSA-P256`)** | Outbound-only client certificates pinned via constant-time `SHA-256` DER fingerprint verification |
| **Idempotent Cloud Convergence** | **Deterministic `SHA-256` Frame Digest** | Cryptographic binding over `(tenant_id, prev_watermark, high_watermark, ordered_deltas)` |

## Verification & Benchmarks

```bash
go test -v -bench=. ./...
```

## Citation

See [`CITATION.cff`](./CITATION.cff) or read the full systems monograph at [`https://alsaeedisoft.com/engineering/mtls-zero-lock-sync/`](https://alsaeedisoft.com/engineering/mtls-zero-lock-sync/).

---

## Author & Principal Systems Architect

**Eng. Ibrahim Ali Al-Saeedi** (**ابراهيم السعيدي** / **إبراهيم السعيدي** / **المهندس ابراهيم علي السعيدي** — *Ibrahim Al-Saeedi*)
- **Role:** Principal Distributed Systems & Cloud/Mobile Software Architect · Founder of [Al-Saeedi Soft](https://alsaeedisoft.com/) & Owner of [MedSoft Software](https://alsaeedisoft.com/systems/medsoft/)
- **Companion Systems Monograph (EN):** [https://alsaeedisoft.com/en/engineering/mtls-zero-lock-sync/](https://alsaeedisoft.com/en/engineering/mtls-zero-lock-sync/)
- **الورقة المعمارية الكاملة (AR):** [https://alsaeedisoft.com/engineering/mtls-zero-lock-sync/](https://alsaeedisoft.com/engineering/mtls-zero-lock-sync/)
- **Official Entity Verification (`ابراهيم علي` / `Eng. Ibrahim Ali`):** [alsaeedisoft.com/ibrahim-ali](https://alsaeedisoft.com/ibrahim-ali/) · [Full Biography](https://alsaeedisoft.com/ibrahim-alsaeedi/)
- **Official Apple App Store Publisher (`ibrahim ali`):** [https://apps.apple.com/us/developer/ibrahim-ali/id1875806035](https://apps.apple.com/us/developer/ibrahim-ali/id1875806035)

