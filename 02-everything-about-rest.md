# 2. Everything you need to know about REST

[Video](https://www.youtube.com/watch?v=uFGJVQvR59A) · Arpit Bhayani

## Remember this

> REST = **thing + action + response format**.  
> HTTP is just the common way to do it (`GET /students/1`).  
> We love it for **tools**. We hate it for **extra work + big JSON**.

## What REST is

- A **style** of talking between client and server  
- **Not** a protocol by itself  
- **Not** “any HTTP URL”

**Thing (resource)** = student, order, book…  
**Action** = get / create / update / delete  
**Response format** = JSON / XML / … (how data is sent; storage can be different)

## Why REST + HTTP work well

| REST idea | In HTTP |
|-----------|---------|
| The thing | URL → `/students/1` |
| The action | Verb → `GET`, `POST`, `PUT`, `DELETE` |

Example: `GET /students/1` = “give me student 1”

**Why everyone uses it:** free tools — cURL, Postman, caches, load balancers, HTTPS.

## Problems (remember DVR)

1. **D**uplicate work — every client does encode/decode + retries  
2. **V**erbose — JSON is big  
3. **R**igid — hard to change how we send data  

So: browser/public APIs often stay REST; inside the company, many move to **RPC/gRPC**.
