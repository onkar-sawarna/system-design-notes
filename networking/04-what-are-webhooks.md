# What are webhooks?

[Zapier](https://zapier.com/blog/what-are-webhooks/) · app-to-app push over HTTP

## Remember this

> **Webhook** = when something happens, App A **pushes** data to App B’s **URL**.  
> Opposite of **polling** (keep asking “anything new?”).  
> Payload over **HTTP** (often JSON / form-encoded) to a unique hook URL.  
> One automated “notify me” wire — not a full API.

## The story

Polling is knocking on your friend’s door every five minutes: “Got any sugar yet?” Webhooks are them **tossing the sugar at your house** the moment they buy some — you don’t ask.

Same idea as bank SMS: you gave them your phone number once; when you spend ₹10 they text you. A webhook is that text for apps. You give Store App the Invoice App’s **webhook URL** (its “phone number”). When Bob checks out, Store POSTs order details to that URL. Invoice App wakes up and creates the invoice — no timer loop checking for new orders.

## What this is about

Webhooks let apps **share real-time events**: PayPal → accounting, WooCommerce → Slack, Twilio → your call router.

Two ways apps sync data:

| | Polling | Webhooks |
|--|---------|----------|
| Who starts? | Consumer asks repeatedly | Producer **pushes** on event |
| Latency | Delayed (poll interval) | Near-instant |
| Work | Lots of empty “no news” calls | Work only when something happens |

```
Polling:                         Webhook:

  You ──?──► Store                 Store ──POST──► You
  You ──?──► Store   (again)              (only when order lands)
  You ──?──► Store
```

Related: [sync vs async microservices](../prerequisites/14-sync-async-microservices.md) · [REST](../prerequisites/02-everything-about-rest.md)

## How they work

1. **Receiver** exposes a URL (e.g. `https://invoice.app/hooks/abc123`).  
2. You paste that URL into the **sender’s** webhook settings.  
3. On event (new order, payment, form submit), sender **serializes** data and sends an HTTP request (**POST** is common; GET with query string is the toy example).  
4. Receiver handles the payload and often replies with **2xx** (got it) or **4xx/5xx** (failed).

```
  [ Ecommerce ]  event: new order
        │
        │  POST https://invoice.app/hooks/abc123
        │  body: { "customer":"bob", "value":10, "item":"paper" }
        ▼
  [ Invoice app ]  → create invoice for Bob
```

Security is often **obscurity** (long random URL per user) plus optional **signature / secret** so you can verify the sender.

## Webhooks vs “the API”

| API | Webhook |
|-----|---------|
| Full vocabulary: create, read, update, delete, query | One job: “when X happens, notify this URL” |
| You **pull** when you need data | They **push** when data is ready |
| You build the ask/retry/polling logic | Automation is the point |

Many products use both: REST for “fetch order #42,” webhooks for “tell me the moment an order is paid.”

## Classic example (from the article)

Bob buys $10 of paper → store must tell the invoice tool.

1. Copy invoice app’s webhook URL → paste into store’s webhook settings.  
2. Store sends something like form-encoded or JSON order fields to that URL.  
3. Invoice app receives it → new invoice. No polling inbox.

## Using them in practice

- Most SaaS: Settings → Webhooks / IPN / “notify URL” → paste receiver URL.  
- Test with a catcher (RequestBin-style) or Postman to see the payload shape.  
- Automation tools (e.g. Zapier) often give you a **Catch Hook** URL so any app that can POST becomes a trigger.

## Gotchas

| Issue | Why it matters |
|-------|----------------|
| Receiver down | Sender may retry — or drop; design for at-least-once |
| Duplicate deliveries | Make handlers **idempotent** (same order twice ≠ two invoices) |
| Trust the body blindly | Verify signatures / secrets when the vendor offers them |
| Slow handler | ACK fast, process async if work is heavy |

## Bottom line

**Webhook** = event-driven HTTP push to a URL you registered. Faster and lighter than polling for “tell the other app when something happens.” Not a replacement for a full API — just the doorbell.
