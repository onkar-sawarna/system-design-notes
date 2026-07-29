# 6. How Swiggy designed and scaled its chatbot

[Video](https://www.youtube.com/watch?v=W8LDyEOPaPY) · Arpit Bhayani

## Remember this

> Chatbot = **decision tree** (pick options, not free typing).  
> Tree lives in a **DB**. Bot talks to Orders/Payments.  
> **Fraud check** before risky actions.  
> Goal metric: **bot efficacy**. If bot dies → chat goes to a **human**.

## Core idea

User sees buttons/options at each step.  
Each choice moves to the next state until done (refund / info / human).

```
state → show options → user picks → next state → … → done
```

## Main parts

| Part | Job |
|------|-----|
| Decision tree (in DB) | Conversation flow; product can update it |
| Chatbot service | Walks the tree |
| Other services | Orders, Payments, Notifications — live answers |
| Fraud system | Stops fake refunds / abuse |
| Agent screen | Human gets full context + fraud score |
| Data pipeline | Moves events between systems (Spark mentioned) |

## Why fraud matters

Bot can give refunds without a human → fraud risk goes up.  
Check fraud **before** money actions.

## If the bot breaks (BCP)

Fall back to simple chat with a support person. Users still get help.

## Key metric

**Bot efficacy** = % of chats solved by bot (not human).  
Higher % = support scales without hiring linearly.

## Bottom line

Automate the common path with a tree. Keep humans for hard cases. Always have a backup path.
