# 8. Best practices that make microservices integration easy

[Video](https://www.youtube.com/watch?v=Wby0d9Li5Hw) · Arpit Bhayani

## Remember this

> Services must talk to each other. Keep it easy with **CASH**:  
> **C**ompatible · **A**gnostic · **S**imple · **H**ide insides.  
> Don’t delete fields suddenly. Change in steps.

## Why this matters

A service alone does little. Real features need clean **interfaces**.

## 4 rules — CASH

### 1. Compatible (old and new clients both work)

Be careful when you change:
- DB schema  
- API response  
- Message format (queues)  

**Do:** add fields carefully; remove later in phases.  
**Don’t:** delete or change types overnight.

### 2. Agnostic (any stack can call you)

Your API should not force others to use your language or framework.  
Keep the cool tech **inside** your service.

### 3. Simple to use

If calling your API is hard, your design failed — even if internals are smart.

Make it easy:
- Simple API  
- Simple data format  
- Common protocols  

### 4. Hide insides

Others should not know:
- Your private queues  
- Your private libraries  
- Your private DB  

Only expose a clear public API (REST / gRPC / events).

## Bottom line

Talk through a **stable public contract** — not through shared tables or internal details.
