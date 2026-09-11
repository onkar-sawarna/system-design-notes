# Gravatar

[gravatar.com](https://gravatar.com/) · Automattic (WordPress.com)

## Remember this

> Identity keyed by **email**, not username.  
> `trim + lowercase → SHA-256 → https://gravatar.com/avatar/{hash}`  
> Sites never store your photo; they **compute the URL**. You update once → WordPress, GitHub, Slack, … all change.

## The story

You have one favorite profile photo. You don’t want to upload it to WordPress,
then GitHub, then Slack, then Stack Overflow — forever chasing your own face.

Gravatar is a shared coat check keyed by email.
You hang your photo once under `you@example.com`.
Any site that knows your email can compute a URL from it
(trim, lowercase, hash) and fetch *that* coat — without storing the file themselves.

Update the photo in one place; every coat-check request starts showing the new one.
Extra emails are extra hooks: work face, personal face, throwaway face.
You’re not logging into each product to change an avatar — you’re changing the shared locker.

## What this is about

**Gravatar** = **G**lobally **R**ecognized **Avatar**. You register a photo (and bio, social links) against an **email address**. Thousands of sites — WordPress comments, GitHub, Slack, Stack Overflow — show that photo by requesting a URL derived from the email. You are not uploading a file to each product.

It is also a free **link-in-bio** profile. Extra emails = extra identities (work vs personal vs anonymous). Profiles can be made more private; you control what is public.

## How a site fetches your face (the system-design bit)

```
  email: "  Ada@Example.COM  "
              │
              ▼  trim + lowercase
         "ada@example.com"
              │
              ▼  SHA-256
         abc123…def
              │
              ▼
  https://gravatar.com/avatar/abc123…def
              │
              ▼
  Browser shows your photo (or default silhouette)
```

```js
const address = String(email).trim().toLowerCase();
const hash = sha256(address);
return `https://gravatar.com/avatar/${hash}`;
```

No API key for the image URL. Hashing avoids putting the raw email in the query string (still guessable if someone knows the email — hashing is not encryption).

Older docs used **MD5**; current snippets use **SHA-256**.

There is a REST API / SDKs if you want the full profile (links, verified URLs), not just the picture.

## Why apps use it

```
  You upload photo ONCE at gravatar.com

  GitHub ──hash(email)──► gravatar.com ──► same face
  Slack  ──hash(email)──► gravatar.com ──► same face
  Blog   ──hash(email)──► gravatar.com ──► same face
```

Zero upload UX for avatars. Comment systems and developer tools get a consistent face for an email they already have.

## Caveats (design interviews)

- **Privacy:** known email → same hash → same profile URL  
- **Availability:** UI depends on gravatar.com unless you **cache/CDN** the image  
- **Missing profile:** default silhouette / identicon if that hash has no account  

```
  Site → gravatar.com down? → broken avatars
  Fix: cache / CDN the image yourself
```

## Bottom line

Shared identity as a **deterministic URL from email**. That’s “update once, sync everywhere.”
