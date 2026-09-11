# Datetime vs Timestamp — which one when?

[Video](https://www.youtube.com/watch?v=zrl_odkY5tI) · ~13 min · Arpit Bhayani

## Remember this

> **DATETIME** = calendar clock you can read (huge range, good for schedules).  
> **TIMESTAMP** = seconds since 1970 stored as int in **UTC** (lighter, good for “when did this happen?”).  
> Past **2038**? Don’t use classic TIMESTAMP. Need date math / appointments? Prefer DATETIME.

## The story

Imagine you run a global meetup app. Someone in Tokyo books “Aug 15, 3:00 PM” for a room in Tokyo. That number is a **calendar face** — the wall clock in the venue. You want the database to keep those digits as they are. That’s **DATETIME**: “write what the human meant on the calendar.”

Now imagine a log line: “user clicked Buy.” You don’t care about the wall clock in Mumbai vs New York — you care about *one* absolute moment so you can sort events worldwide. That’s **TIMESTAMP**: store “how many seconds since 1970 UTC,” then show each person their local clock when displaying.

Classic TIMESTAMP is like a 4-digit odometer that maxes out in 2038. DATETIME is a paper calendar that goes to year 9999. Schedules and birthdays → DATETIME. “When did this happen in the system?” → TIMESTAMP (or a modern 64-bit time type).

## What this is about

Databases need a type for “a moment in time.” MySQL (and similar engines) give you two common ones: **DATETIME** and **TIMESTAMP**. They look similar on screen (`2026-08-15 10:30:00`) but they **store** the value differently and treat **timezones** differently. Pick the wrong one and you hit the 2038 limit, timezone bugs, or awkward date math.

This note is a decision guide: user-facing calendars vs system event times.

## What each stores

Think of it like two ways to remember “3pm on Aug 15”:

```
DATETIME  = write the calendar digits as-is
            "2026-08-15 15:00:00"  → stored exactly like that

TIMESTAMP = "how many seconds since Jan 1, 1970 UTC?"
            same moment → one integer (UTC), display converts to local
```

| | DATETIME | TIMESTAMP |
|---|----------|-----------|
| Meaning | Date + time as a calendar value | Epoch seconds (int) since 1 Jan 1970 **UTC** |
| Range (typical 32-bit TIMESTAMP) | Year **1000 → 9999** | **1970 → Jan 2038** |
| Size (MySQL today) | ~**5** bytes (+ fraction) | ~**4** bytes (+ fraction) |
| Human readable in DB? | Yes | Often looks like a number / needs conversion |

Fractional seconds (ms/µs) cost **extra 0–3 bytes** if you ask for them.

**2038 problem:** classic TIMESTAMP is a 32-bit Unix time. After ~19 Jan 2038 it overflows — like a car odometer rolling past its max digits. DATETIME does not have that ceiling. (Some engines now have 64-bit timestamps — check yours.)

```
Classic TIMESTAMP range (32-bit):

  1970 ●════════════════════════════● 2038
       |         usable window      |  ← then overflow
```

## Timezone behavior (the real trap)

- **TIMESTAMP:** stored as UTC. On write/read the server converts using the **connection timezone**. Same row can *look* different if two sessions use different TZs. Good for “this event happened at an absolute instant.”
- **DATETIME:** stores exactly the digits you gave it — **no auto TZ convert**. Good for “3pm local on this calendar day” (a movie showtime that should not jump when you travel).

```
Same instant, TIMESTAMP, two sessions:

  Session (India, IST)   reads →  2026-08-15 15:00:00
  Session (UTC)          reads →  2026-08-15 09:30:00
                              ↑
                     same UTC seconds on disk

DATETIME (movie at 3pm local):

  You insert "15:00:00" → always shows "15:00:00"
  (no silent shift when someone connects from another TZ)
```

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

```
  Appointments / showtimes  →  DATETIME
  created_at / logs / events →  TIMESTAMP
```

## Bottom line

**Schedule / show to users → DATETIME.**  
**Log “when it happened” → TIMESTAMP.**  
Always check your DB docs — sizes and ranges differ by engine/version.
