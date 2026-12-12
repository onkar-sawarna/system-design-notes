# What happens when you type a URL into your browser?

[Video](https://www.youtube.com/watch?v=4lb3dAtKcJo) · ~10 min · Arpit Bhayani

## Remember this

> URL = **scheme** + **domain** + **path** + **query**.  
> Flow: **DNS** (name → IP) → **TCP** connect → **HTTP** request → server work → **HTTP** response → **render** (and more GETs for CSS/images/JS).  
> Browser + OS **cache** DNS so you don’t resolve google.com every time.  
> Protocol = shared message format both sides understand (here: HTTP).

## The story

You type `https://www.google.com/api/search?q=home` and press Enter. It feels instant. Behind the curtain the browser is doing a scavenger hunt: “What’s Google’s street address (IP)?” → knock on the door (TCP) → ask in a language both speak (HTTP GET) → kitchen cooks the page → HTML comes back → browser paints it, then runs off again for CSS, images, and JS.

That’s this video: the **10,000-foot path** from address bar to pixels — not every CDN/LB detail yet.

## What this is about

A walkthrough of what the browser and internet do when you hit a URL. Foundation for later deep dives (build your own DNS, protocols, etc.). Related: [How DNS works](../networking/01-how-dns-works.md).

## Anatomy of a URL

Example: `https://www.google.com/api/search?q=home`

| Piece | Example | Job |
|-------|---------|-----|
| **Scheme** | `https` | Protocol to use (HTTP, HTTPS, WS, WSS, …) |
| **Domain** | `www.google.com` | Human-readable host name |
| **Path** | `/api/search` | Resource on that host |
| **Query** | `q=home` | Extra key=value metadata |

## Step by step

```
  Type URL
     │
     ▼
  1. DNS: domain → IP   (browser cache → OS cache → resolvers / root / TLD …)
     │
     ▼
  2. TCP connect to that IP
     │
     ▼
  3. Send HTTP request (e.g. GET /api/search?q=home HTTP/1.1 + headers)
     │
     ▼
  4. Server parses → business logic (file / DB / 404) → HTTP response
     │
     ▼
  5. Browser parses status + Content-Type + body → render HTML
     │
     ▼
  6. Extra GETs for CSS, images; run inline JS (may trigger more API calls)
```

### 1. DNS resolution
Machines talk by **IP**. Humans remember `google.com`, not `17.x.x.x`. DNS turns name → IP (root → TLD like `.com` → authoritative, etc.).

**Caches:** browser, then OS — IPs rarely change, so skip the full lookup when possible.

### 2. TCP connection
Browser opens a **TCP** connection to that IP. In reality that “IP” may sit behind load balancers / gateways / many machines — one logical door for this video.

### 3. HTTP request
Over TCP, both sides speak **HTTP** (message format). Typing a URL usually means a **GET**. Rough shape:

```
GET /api/search?q=home HTTP/1.1
Host: www.google.com
Connection: keep-alive
…
```

Headers = extra metadata. Body may be empty on GET.

### 4. Server side
Parse request → run logic (read a file, hit a DB, or error) → wrap result in an **HTTP response**:

```
HTTP/1.1 200 OK
Content-Type: text/html
Content-Length: 2092

<html>…</html>
```

### 5–6. Browser render + follow-ups
- `text/html` → paint the page.  
- Unknown type (e.g. some PDFs) → often **download** instead.  
- Linked CSS / `<img>` → more GETs (same DNS→TCP→HTTP path).  
- Inline JS runs in the engine (e.g. Chrome V8) and may fire more API calls.

## Bottom line

Address bar → **DNS** → **TCP** → **HTTP** ask → server work → **HTTP** answer → **render** (+ more requests for assets/JS). One URL click hides a whole stack of lookups, connections, and protocols.
