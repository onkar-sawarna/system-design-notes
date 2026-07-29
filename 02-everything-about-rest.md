# 2. Everything you need to know about REST

[Video](https://www.youtube.com/watch?v=uFGJVQvR59A) · Arpit Bhayani

## Recall in 10 sec

> REST = **resource + action + representation**. HTTP is just the popular transport (verb = action, URL = resource). Loved for **tooling**; hated for **boilerplate + fat JSON**.

## What REST is (and isn’t)

- **Is:** a style for how client asks / server answers  
- **Isn’t:** a protocol, and isn’t “any HTTP endpoint”  

**Resource** = anything you act on (student, order, book)  
**Action** = get / create / update / delete  
**Representation** = how data is sent (JSON/XML/…) — storage format is separate  

## Why REST + HTTP stick together

| REST idea | HTTP maps to |
|-----------|--------------|
| Resource | URL → `/students/1` |
| Action | Verb → `GET` / `POST` / `PUT` / `DELETE` |

`GET /students/1` = “read student 1”

**Why everyone uses it:** free ecosystem — cURL, Postman, caches, LBs, TLS, tracing. Browsers already speak this.

## Downsides (remember: D-V-R)

1. **D**uplicate work — every client does serde + retries  
2. **V**erbose — JSON is fat  
3. **R**igid — hard to change transport; some stacks weak on PUT/DELETE  

→ Public/browser APIs often stay REST; internal service-to-service often moves to **RPC/gRPC**.

## One picture (only if stuck)

```
  Client  --(action on resource)-->  Server
  Client  <--(representation)------  Server
```
