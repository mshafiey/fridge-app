# ADR-0013: Simple sensor provisioning by admin

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
A sensor with a certificate is not enough: it needs a fridge (place, safe range, people to alert). We want the simplest safe way now.

## 🎯 Decision
**An Admin adds the fridge and its sensor ID in the app. The app issues a client certificate for that sensor ID from our CA. The sensor (or simulator) uses it to connect.**

## 💡 Why
- Only registered sensors can send data (ingest drops unknown ones, ADR-0012).
- One simple flow, fully under our control.
- The simulator can fetch its certificates automatically for load tests.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Admin registers, app issues cert | Simple, full control | Manual step per sensor |
| Factory cert + claim code (QR) | Works with market sensors | Needs vendor CA trust, more code |
| Auto-discover, assign later | Easy install | Unknown devices can connect |

## 🔁 What changes
- Good: secure from day one, small code.
- Later: add claim codes when real market sensors arrive.
