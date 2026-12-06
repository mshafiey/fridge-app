# ADR-0014: Worker drops readings from unknown sensors

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
ADR-0012 said ingest drops unknown sensors. But ingest should never touch the database, and the sensor list lives there.

## 🎯 Decision
**The worker checks the sensor ID against active fridges (cached, refreshed every 30 s) and drops unknown ones. Ingest only checks format and limits.**

## 💡 Why
- Ingest stays fast and stateless.
- The broker already refuses sensors without our certificate, so unknown ones are rare.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Worker checks | Ingest needs no DB | Unknown data reaches the queue |
| Ingest checks | Drops earlier | Ingest needs DB access or a sync |

## 🔁 What changes
- Good: clean split, one owner of the DB.
- Cost: a newly added sensor may wait up to 30 s before its data counts.
