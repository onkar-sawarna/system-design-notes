# 6. How Swiggy designed and scaled its chatbot

[Video](https://www.youtube.com/watch?v=W8LDyEOPaPY) · Arpit Bhayani

## Remember this

> Chatbot = **decision tree** (pick options, not free typing).  
> Tree lives in a **DB**. Bot talks to Orders/Payments.  
> **Fraud check** before risky actions.  
> Goal metric: **bot efficacy**. If bot dies → chat goes to a **human**.

## The story

Picture a busy restaurant host with a laminated card of choices: “Where’s my order?” → “Cancel?” → “Refund?” Guests tap buttons; they don’t write novels. That’s Swiggy’s chatbot — a decision tree (guided options) living in a database so product can rewrite the card without shipping a new app.

When the path hits money — a refund — a fraud check stands at the till first. Fake “I never got my food” shouldn’t empty the register. If the host’s card system dies, diners still get a human waiter: business continuity, not “sorry, bot offline.”

You measure success as bot efficacy: what percent of chats the bot closes alone. More efficacy means support scales without hiring one agent per order spike.

## What this is about

Food-delivery support volume grows with orders. Hiring support 1:1 does not scale. Swiggy’s chatbot is mostly a **guided decision tree** (buttons: “Where is my order?” → “Cancel” → …), not a free-form LLM chat.

Product can change the tree in the **database** without a full app release. The system-design lesson is: automate the **common** path, gate **money** with fraud, always have a **human fallback**.

## Core idea

```
  [Start]
     │
     ▼
  Show options ──user picks──► next state ──► … ──► Done
     │                                              │
     │                                    ┌─────────┼─────────┐
     │                                    ▼         ▼         ▼
     │                                 "ETA is…"  refund   handoff
     │                                                     to human
```

Done might be “here’s your ETA,” a refund, or handoff to an agent.

## Main parts

```
  User phone
      │
      ▼
  ┌──────────────┐     reads/writes      ┌─────────────────┐
  │ Chatbot svc  │◄─────────────────────►│ Decision tree DB │
  └──────┬───────┘                       └─────────────────┘
         │
    ┌────┼────────────┬──────────────┐
    ▼    ▼            ▼              ▼
 Orders  Payments  Notifications  Fraud check
                                    │
                                    │ before money moves
                                    ▼
                              Agent screen
                           (context + fraud score)
```

| Part | Job |
|------|-----|
| Decision tree (in DB) | Conversation flow; product can update it |
| Chatbot service | Walks the tree, calls other APIs |
| Other services | Orders, Payments, Notifications — live answers |
| Fraud system | Stops fake refunds / abuse **before** money moves |
| Agent screen | Human gets full context + fraud score |
| Data pipeline | Moves events between systems (Spark mentioned) |

## Why fraud matters

The bot can trigger refunds without a human. That raises fraud. Check fraud **before** any money action, not after.

```
  User: "refund me"
           │
           ▼
     Fraud OK? ──no──► block / escalate
           │ yes
           ▼
     Call Payments
```

## If the bot breaks (BCP)

**Business continuity:** fall back to ordinary chat with a support person so users are not stuck.

```
  Bot healthy  →  bot handles chat
  Bot down     →  route to human agent (don't leave users hanging)
```

## Key metric

**Bot efficacy** = % of chats **solved by the bot** (not a human). Higher % = support scales without hiring linearly. Track it like an SLO.

## Bottom line

Automate the common path with a tree. Keep humans for hard cases. Always have a backup path. Measure efficacy, not just “we have a bot.”
