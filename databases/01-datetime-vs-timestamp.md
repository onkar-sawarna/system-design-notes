# Datetime vs Timestamp — which one when?

[Video](https://www.youtube.com/watch?v=zrl_odkY5tI) · ~13 min · Arpit Bhayani

## Remember this

> **DATETIME** = calendar clock you can read (huge range, good for schedules).  
> **TIMESTAMP** = seconds since 1970 stored as int in **UTC** (lighter, good for “when did this happen?”).  
> Past **2038**? Don’t use classic TIMESTAMP. Need date math / appointments? Prefer DATETIME.

## What each stores

| | DATETIME | TIMESTAMP |
|---|----------|-----------|
| Meaning | Date + time as calendar value | Epoch seconds (int) since 1 Jan 1970 UTC |
| Range (typical) | Year **1000 → 9999** | **1970 → Jan 2038** (32-bit limit) |
| Size (MySQL today) | ~**5** bytes (+ fraction) | ~**4** bytes (+ fraction) |
| Human readable in DB? | Yes | Looks like a number / needs conversion |

Fractional seconds (ms/µs) cost **extra 0–3 bytes** if you ask for them.

## Timezone behavior (important)

- **TIMESTAMP:** DB stores **UTC**. On write/read it converts using the **connection timezone**. Same row can *look* different if session TZ differs.  
- **DATETIME:** stores what you gave it — **no auto TZ convert**.

## When to use which

**Prefer DATETIME when:**
- User/schedule times: appointments, movie slots, calendar events  
- You need dates **beyond 2038** (or far past)  
- You want built-in date functions (`DATE_ADD`, diff, etc.)  
- You want an easy-to-read value in the console  

**Prefer TIMESTAMP when:**
- System event time: `created_at`, tweet time, transaction time, metrics ingest  
- You mostly **record** “this happened now,” not heavy date math  
- You want a lighter, faster integer-style value  

## Bottom line

Rule of thumb (not a law):  
**Schedule / show to users → DATETIME.**  
**Log “when it happened” → TIMESTAMP.**  
Always check your DB docs — sizes and ranges can differ by engine/version.
