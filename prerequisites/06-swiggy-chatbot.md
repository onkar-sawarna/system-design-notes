# 6. How Swiggy designed and scaled its chatbot

[Video](https://www.youtube.com/watch?v=W8LDyEOPaPY) · Arpit Bhayani

## Remember this

> Chatbot = **decision tree** (pick options, not free typing).  
> Tree lives in a **DB**. Bot talks to Orders/Payments.  
> **Fraud check** before risky actions.  
> Goal metric: **bot efficacy**. If bot dies → chat goes to a **human**.

## What this is about

Food-delivery support volume grows with orders. Hiring support 1:1 does not scale. Swiggy’s chatbot is mostly a **guided decision tree** (buttons: “Where is my order?” → “Cancel” → …), not a free-form LLM chat. Product can change the tree in the **database** without a full app release. The system-design lesson is: automate the **common** path, gate **money** with fraud, always have a **human fallback**.

## Core idea

```
state → show options → user picks → next state → … → done
```

Done might be “here’s your ETA,” a refund, or handoff to an agent.

## Main parts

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

## If the bot breaks (BCP)

**Business continuity:** fall back to ordinary chat with a support person so users are not stuck.

## Key metric

**Bot efficacy** = % of chats **solved by the bot** (not a human). Higher % = support scales without hiring linearly. Track it like an SLO.

## Bottom line

Automate the common path with a tree. Keep humans for hard cases. Always have a backup path. Measure efficacy, not just “we have a bot.”
