# Redis geospatial

[Docs](https://redis.io/docs/latest/develop/data-types/geospatial/) · Redis

## Remember this

> Store **lon/lat + name** in a geo index → ask “what’s **near me**?”  
> **GEOADD** pins points; **GEOSEARCH** finds them in a **radius** or **box**.  
> Built on a **sorted set** under the hood (geohash → score).  
> Simple “nearby X” apps — not full GIS / Redis Search geo.

## The story

You’re building a bike-rental app. On a map you drop pins: station 1, 2, 3 — each with a longitude and latitude. A rider opens the phone and asks: “What stations are within 5 km of where I’m standing?”

Redis geospatial is that pin board. **GEOADD** sticks pins onto a named key (`bikes:rentable`). **GEOSEARCH** draws a circle (or box) around you and lists which pins fall inside — optionally with how far each one is.

Everyday picture: a corkboard city map. You don’t scan every street yourself; Redis already indexed the pins so “nearby” is a quick lookup, not a brute-force walk through millions of rows in your app.

## What this is about

Redis **geospatial indexes** store coordinates and answer proximity queries: nearby drivers, stores, delivery hubs, park attractions.

Don’t confuse this with **Redis Search** geo features — those are richer (more query shapes / formats). The built-in geo type is for **simple** “points near a point” use cases.

```
  Map key: bikes:rentable

       · station:3
              · station:2
         YOU ●──── 5 km circle ────
              · station:1

  GEOSEARCH … BYRADIUS 5 km  →  stations inside the circle
```

## Core commands

| Command | Job |
|---------|-----|
| **GEOADD** | Add member(s) with longitude, latitude |
| **GEOSEARCH** | Find members in a circle or box (prefer this; Redis 6.2+) |
| **GEOSEARCHSTORE** | Same search, write results to another key |
| **GEODIST** | Distance between two members |
| **GEOPOS** | Get lon/lat back for a member |
| **GEOHASH** | Geohash string for a member |
| **GEORADIUS** / **BYMEMBER** | Older radius APIs (still work; GEOSEARCH is the modern one) |

Order on add: **longitude first, then latitude** (easy to swap by mistake).

## Bike stations example

```
> GEOADD bikes:rentable -122.27652 37.805186 station:1
(integer) 1
> GEOADD bikes:rentable -122.2674626 37.8062344 station:2
(integer) 1
> GEOADD bikes:rentable -122.2469854 37.8104049 station:3
(integer) 1

> GEOSEARCH bikes:rentable FROMLONLAT -122.2612767 37.7936847 BYRADIUS 5 km WITHDIST
1) 1) "station:1"
   2) "1.8523"
2) 1) "station:2"
   2) "1.4979"
3) 1) "station:3"
   2) "2.2441"
```

```
  GEOADD key  lon        lat       member
              │           │          │
              └─ west/east ┴─ south/north ┴─ your id string

  GEOSEARCH key FROMLONLAT lon lat BYRADIUS r km [WITHDIST]
                         └─ center of search ─┘
```

## How Redis stores it (intuition)

Under the hood each point becomes a **geohash** (location encoded as a number) stored as the **score** of a **sorted set** member. Nearby places get nearby scores → Redis can range-scan for “in this area” efficiently.

```
  Your mental model:          Redis actually:

  pin on a map         →      sorted-set member
  lon/lat              →      geohash score
  "near me" query      →      score range + distance filter
```

Precision is good for city / neighborhood apps; it’s not survey-grade GIS.

## When to use / not

| Use geo type when… | Reach for something else when… |
|--------------------|--------------------------------|
| “Stores within 2 km” | Complex polygons, routing, full-text + geo |
| Live driver locations (hot set in RAM) | Huge cold archive on disk only |
| Simple radius / box queries | Need Redis Search’s richer geo indexing |

## Bottom line

**GEOADD** = drop pins. **GEOSEARCH** = “what’s inside this circle/box?” Fast nearby search on a Redis key — perfect for “find X near me,” not a full mapping engine.
