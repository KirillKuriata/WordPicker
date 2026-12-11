# WordPicker

**WordPicker** is a minimalist FULL VIBECODED self-hosted web application (PWA) for learning words and phrases using scientifically grounded spaced repetition based on the **FSRS-5** algorithm. Built with a lightweight **Go** backend (~10–20 MB RAM, single binary without CGo) and a monochrome gray React PWA designed for **iPhone** and **desktop**.

---

## Key Features

- **FSRS-5 algorithm** — a modern memory model (DSR: Difficulty, Stability, Retrievability) that outperforms the classic SM-2 algorithm in retention efficiency.
- **Simple 3-button rating** — `Incorrect`, `Almost correct`, and `Correct` (`Неправильно`, `Майже правильно`, `Правильно` in the Ukrainian UI) with a preview of the next interval under each button.
- **Flexible CSV import & export** — supports UTF-8 and UTF-8 BOM (Excel), Cyrillic scripts, automatic delimiter detection (`,`, `;`, tab), quoted fields, line breaks, column mapping, and duplicate skipping.
- **Decks & card management** — pick a deck from the home screen after signing in, create a starter demo deck in one click, and search, add, edit, or delete cards.
- **Statistics & streak** — reviews completed today, accuracy rate, consecutive-day streak, and count of mastered cards.
- **Mobile-first iPhone PWA** — add to Home Screen in Safari, `safe-area` support, light gray and dark graphite themes, 3D card flip animation, and desktop keyboard shortcuts.
- **Multi-user & private by design** — registration/login with `scrypt` password hashing, `HttpOnly` cookie sessions, embedded SQLite (WAL mode, pure-Go `modernc.org/sqlite`), and an option to disable registration (`ALLOW_REGISTRATION=false`).

---

## How FSRS-5 Works in WordPicker

**FSRS-5 (Free Spaced Repetition Scheduler v5)** is an open spaced repetition algorithm based on the three-component memory model (DSR):

1. **Difficulty (`D`, 1–10)** — the intrinsic difficulty of a specific card.
2. **Stability (`S`, in days)** — the interval over which recall probability drops from 100% to the target retention level (**90%**).
3. **Retrievability (`R`, 0–1)** — the estimated probability of recalling the card right now:
   $$R(t, S) = \left(1 + \frac{19}{81} \cdot \frac{t}{S}\right)^{-0.5}$$

The 3 rating buttons:

| UI Button | Rating (`rating`) | FSRS-5 Meaning | Behavior |
| --- | :---: | --- | --- |
| **Incorrect** | `1` | Again (lapse) | Returns the card to a short relearning step (`1 min` / `5 min`), increases difficulty `D`, and lowers stability `S` |
| **Almost correct** | `2` | Hard (with effort) | Short step (`10 min`) for new/learning cards, or a shortened interval (with factor `w15`) for review cards |
| **Correct** | `3` | Good (confident) | Schedules the optimal interval for 90% target retention |

The study queue prioritizes cards in the following order:
1. Due `learning` / `relearning` cards.
2. Due `review` cards.
3. New cards (`new`).
4. Upcoming `learning` / `relearning` cards within a 15-minute *learn-ahead* window so you can finish your session smoothly.

---

## CSV Import Format

WordPicker supports standard CSV/TSV files exported from Excel, Google Sheets, Notion, and text editors:

- **Encoding**: UTF-8 or UTF-8 with BOM (recommended for Excel with Cyrillic text).
- **Delimiters**: automatic detection of comma `,`, semicolon `;`, and tab `\t` (or manual selection).
- **Header row**: optional, though headers like `front,back,note` (or `слово,переклад,приклад`, `english,ukrainian,note`, etc.) enable automatic column mapping.
- **Quotes & commas**: values containing commas or line breaks are wrapped in double quotes `"..."` according to RFC 4180.

Ready-to-use sample with 15 cards: [examples/english_sample.csv](examples/english_sample.csv).

---

## Local Setup & Development

Requirements: **Go 1.24+** (for the backend) and **Node.js 20+** (only for building/running the frontend dev server).

```bash
# 1. Install client dependencies and server Go modules
npm run install:all

# 2. (Optional) copy environment variables template
cp .env.example .env

# 3. Start in development mode (in two terminals)
npm run dev:server   # Go API on http://localhost:3000
npm run dev:client   # Vite Dev Server on http://localhost:5173 (proxies /api)
```

Local build, tests, and production run:

```bash
# Build frontend (client/dist) and Go binary (server/bin/wordpicker)
npm run build

# Run all Go unit and integration tests with coverage
npm test

# Start the server (serves both API and built client/dist assets on :3000)
npm start
```

---

## Deployment on AWS + Tailscale + iPhone

A step-by-step guide to deploying in Docker (~25 MB Alpine image + static Go binary) on AWS EC2 / Lightsail with private HTTPS via Tailscale (no public ports exposed), installing on iPhone, and configuring SQLite backups:

👉 **[DEPLOY_AWS_TAILSCALE.md](DEPLOY_AWS_TAILSCALE.md)**
