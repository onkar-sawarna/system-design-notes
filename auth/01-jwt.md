# JSON Web Tokens

[jwt.io introduction](https://www.jwt.io/introduction#what-is-json-web-token-structure) · RFC 7519

## Remember this

> JWT = three Base64Url chunks: **`header.payload.signature`**.  
> **Signed** = tamper-proof, **not secret** — anyone can read the payload. Don’t put passwords in it.  
> Common use: login once → send `Authorization: Bearer <jwt>` on later requests.

## The story

Think of a clear plastic badge with a wax seal on the edge.
Anyone can read what’s printed: “User 123, valid until Friday.”
But if you scribble a different name, the seal breaks — the door knows it’s fake.

That’s a JWT. After login, the server hands you this badge.
On every later request you show it (`Authorization: Bearer …`).
The API checks the seal (signature) and the expiry clock — no need to look up a session
in a big guestbook every single time. That’s the “stateless” pitch.

The catch beginners miss: see-through means *not secret*.
Don’t write passwords or credit cards on the badge.
Signed proves “nobody changed this”; it does not mean “only I can read this.”

## What this is about

A **JSON Web Token** is a compact string you can put in an HTTP header to prove “this request is from user X, until time T.”

After login, the server gives the client a JWT. The client sends it on later API calls. The API **verifies the signature** (and expiry) instead of looking up a session in the DB every time — that’s why people call it **stateless** auth.

It is an open standard (RFC 7519). This page is about **signed** tokens (integrity). Tokens can also be **encrypted** (JWE) for secrecy; most APIs use signed-only JWTs, so the payload is **readable by anyone** who has the string.

## Structure

Think of a **sealed envelope you can see through**: anyone can read the letter; the wax seal proves nobody changed it.

```
  eyJhbGciOiJIUzI1NiJ9 . eyJzdWIiOiIxMjMifQ . SflKxwRJSMeKKF2QT4fwp
  └────── header ──────┘ └──── payload ────┘ └──── signature ─────┘

  header     = how it was signed (alg, typ)
  payload    = claims about the user (sub, exp, …)  ← readable!
  signature  = proves header+payload weren’t changed
```

### Header
```json
{ "alg": "HS256", "typ": "JWT" }
```
Base64Url-encoded. `alg` is HMAC with a **shared secret** (`HS256`) or RSA/ECDSA with a **public/private** key pair (`RS256`, …).

### Payload (claims)
Claims = statements about an entity (usually the user).

| Kind | What |
|------|------|
| **Registered** | Standard short names: `iss` (issuer), `exp` (expiry), `sub` (subject/user id), `aud` (audience), `iat` (issued at), `nbf` (not before) |
| **Public** | Custom, but namespaced or IANA-registered so two apps don’t clash |
| **Private** | Agreed only between two parties |

Example:
```json
{ "sub": "1234567890", "name": "John Doe", "admin": true }
```
Also Base64Url — **anyone can decode this**. Do not put passwords or secrets here unless the token is encrypted.

### Signature
```
  HMACSHA256(
    base64Url(header) + "." + base64Url(payload),
    secret)
```

```
  Attacker changes payload:  admin:false → admin:true
       │
       ▼
  Signature no longer matches → API rejects
```

With a private key, the signature also proves **who issued** the token.

## How it works (auth)

```
  1. Login
  User ──password──► Auth server ──JWT──► User stores token

  2. Later API call
  User ── Authorization: Bearer <jwt> ──► API
                                            │
                                            ▼
                                      check signature
                                      check exp / iss / aud
                                            │
                                       ok → handle request
```

1. User logs in with username/password (or OAuth).  
2. Auth server returns a JWT (often an access token).  
3. Client stores it (careful: browser storage is XSS-prone) and sends  
   `Authorization: Bearer <token>`  
4. API checks signature + `exp` / `iss` / `aud`. If claims already have `sub` and roles, you may skip a DB hit.

Keep tokens **short-lived**. HTTP headers often cap around **8 KB** — don’t dump every permission into the JWT. CORS is simpler than cookie sessions because you aren’t sending cookies cross-site.

## Validate vs verify vs decode

| Word | Meaning |
|------|---------|
| **Validate** | Three parts? Base64Url? `exp` not past? `nbf` not in the future? |
| **Verify** | Signature matches; `iss` / `aud` are who you trust |
| **Decode** | Base64Url → JSON. **No key.** Anyone can decode. |

```
  Decode  = read the postcard          (no key needed)
  Verify  = check the wax seal         (needs secret / public key)
  Validate = also check expiry, shape, issuer rules
```

People often say “verify” for validate + verify together.

**Encode** = JSON → Base64Url + sign. **Decode** = reverse (read). Checking the signature is a separate step.

## Why JWT vs SAML / SWT

JSON is smaller than XML **SAML**. Parsers exist in every language. JWT can use HMAC **or** public-key signing; **SWT** is HMAC-only. That’s why JWT won for SSO and mobile APIs.

## Bottom line

Compact signed JSON for HTTP. Trust the **signature** and expiry, never the **privacy** of the payload.
