# Datetime vs Timestamp — which one when?

[Video](https://www.youtube.com/watch?v=zrl_odkY5tI) · ~13 min · Arpit Bhayani

## Remember this

> **DATETIME** = calendar clock you can read (huge range, good for schedules).  
> **TIMESTAMP** = seconds since 1970 stored as int in **UTC** (lighter, good for “when did this happen?”).  
> Past **2038**? Don’t use classic TIMESTAMP. Need date math / appointments? Prefer DATETIME.

## What this is about

Databases need a type for “a moment in time.” MySQL (and similar engines) give you two common ones: **DATETIME** and **TIMESTAMP**. They look similar in the UI (`2026-08-15 10:30:00`) but they **store** and **timezone-convert** differently. Picking the wrong one bites you with the 2038 limit, timezone bugs, or clumsy date math.

This note is a decision guide: user-facing calendars vs system event times.

## What each stores

| | DATETIME | TIMESTAMP |
|---|----------|-----------|
| Meaning | Date + time as a calendar value | Epoch seconds (int) since 1 Jan 1970 **UTC** |
| Range (typical 32-bit TIMESTAMP) | Year **1000 → 9999** | **1970 → Jan 2038** |
| Size (MySQL today) | ~**5** bytes (+ fraction) | ~**4** bytes (+ fraction) |
| Human readable in DB? | Yes | Often looks like a number / needs conversion |

Fractional seconds (ms/µs) cost **extra 0–3 bytes** if you ask for them.

**2038 problem:** classic TIMESTAMP is a 32-bit Unix time. After ~19 Jan 2038 it overflows. DATETIME does not have that ceiling. (Some engines now have 64-bit timestamps — check yours.)

## Timezone behavior (the real trap)

- **TIMESTAMP:** stored as UTC. On write/read the server converts using the **connection timezone**. Same row can *look* different if two sessions use different TZs. Good for “this event happened at an absolute instant.”
- **DATETIME:** stores exactly the digits you gave it — **no auto TZ convert**. Good for “3pm local on this calendar day” (a movie showtime that should not jump when you travel).

## When to use which

**Prefer DATETIME when:**
- User/schedule times: appointments, movie slots, calendar events  
- You need dates **beyond 2038** (or far in the past)  
- You want built-in date functions (`DATE_ADD`, datediff, extract month)  
- You want an easy-to-read value in the console  

**Prefer TIMESTAMP when:**
- System event time: `created_at`, tweet time, payment captured at, metrics ingest  
- You mostly **record** “this happened now,” not heavy calendar math  
- You want a lighter integer-style value and UTC as the source of truth  

## Bottom line

**Schedule / show to users → DATETIME.**  
**Log “when it happened” → TIMESTAMP.**  
Always check your DB docs — sizes and ranges differ by engine/version.
