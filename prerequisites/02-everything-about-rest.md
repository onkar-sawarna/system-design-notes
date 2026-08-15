# 2. Everything you need to know about REST

[Video](https://www.youtube.com/watch?v=uFGJVQvR59A) · Arpit Bhayani

## Remember this

> REST = **thing + action + response format**.  
> HTTP is just the common way to do it (`GET /students/1`).  
> We love it for **tools**. We hate it for **extra work + big JSON**.

## What this is about

**REST** (Representational State Transfer) is a **style** for client–server APIs, not a protocol and not “any URL that uses HTTP.” You expose **resources** (things) and **actions** on them, and you pick a **representation** (usually JSON). Almost everyone implements REST over **HTTP** because browsers, cURL, Postman, caches, and load balancers already speak it.

This note is the mental model plus why teams still move **internal** traffic to gRPC later.

## What REST is

- **Thing (resource)** = student, order, book  
- **Action** = get / create / update / delete  
- **Response format** = JSON / XML / … (how bytes look on the wire; storage can be a different shape)

## Why REST + HTTP work well

| REST idea | In HTTP |
|-----------|---------|
| The thing | URL → `/students/1` |
| The action | Verb → `GET`, `POST`, `PUT`, `PATCH`, `DELETE` |

Example: `GET /students/1` = “give me student 1.”

**Why everyone uses it:** free tooling — cURL, Postman, CDNs/caches that understand `GET`, HTTPS, status codes.

## Problems (remember DVR)

1. **D**uplicate work — every client encodes/decodes JSON and retries  
2. **V**erbose — JSON is large vs binary  
3. **R**igid — evolving the contract (fields, types) is painful  

So: **public / browser APIs** often stay REST. **Inside** the company, many teams use **RPC/gRPC** (smaller payloads, codegen, streaming).

## Bottom line

REST = resource + verb + representation. HTTP made it universal. Verbose JSON is why internals often aren’t REST.
