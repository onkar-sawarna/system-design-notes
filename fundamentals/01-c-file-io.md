# C File I/O — open, read, write, close

[Programiz](https://www.programiz.com/c-programming/c-file-input-output)

## Remember this

> `FILE *fptr` + `fopen` / read-write / `fclose`.  
> Text: `fprintf` / `fscanf`. Binary: `fwrite` / `fread`.  
> Modes matter: `r` needs an existing file; `w` **overwrites**; `a` appends.  
> Jump around with `fseek` instead of reading everything first.

## The story

Think of your program’s variables as sticky notes on a desk. When you leave the room
(the process exits), the cleaner sweeps the desk — those notes are gone. A **file** is a
folder in a filing cabinet: it survives until you deliberately throw it away, and someone
else can open it tomorrow or on another machine.

In C you don’t rummage the cabinet with bare hands. You get a handle (`FILE *`) from `fopen`,
read or write through it, then `fclose` so buffers flush and the drawer latches.
Modes are the keys: `"r"` only opens an existing folder; `"w"` empties it first (dangerous
if you meant “add”); `"a"` only writes at the end. Text mode is readable letters (`fprintf` /
`fscanf`); binary mode is raw bytes (`fwrite` / `fread`) — denser, not human-friendly.

Need the last page without reading the whole novel? `fseek` jumps the bookmark to an offset.
The mental loop never changes: open → check it worked → read/write (maybe seek) → always close.

## What this is about

When a C program exits, variables in RAM are gone. A **file** keeps data on disk so you can reload it later, share it, or feed big inputs without typing them again.

This tutorial is the standard-library API in `<stdio.h>`: how to create/open a file, write or read text or binary, seek to a position, and close.

## Why files?

| Need | Why a file helps |
|------|------------------|
| Survive process exit | Data outlives the program |
| Bulk input | Read from disk instead of typing |
| Move data | Copy the file to another machine |

```
  RAM (gone on exit)          Disk (stays)
  ┌──────────────┐            ┌──────────────┐
  │  int count   │  ─write─►  │  data.txt    │
  └──────────────┘            └──────────────┘
        ▲                            │
        └──────── fread / fscanf ────┘  next run
```

## Text vs binary

| | Text (`.txt`) | Binary (`.bin`) |
|--|----------------|-----------------|
| Contents | Readable characters | Raw bytes (0/1 layout) |
| Edit | Any text editor | Harder; not human-friendly |
| Typical API | `fprintf` / `fscanf`, `fputc` / `fgetc` | `fwrite` / `fread` |
| Tradeoff | Easy, larger, less “secure by obscurity” | Compact, denser, opaque |

## The four operations

```
  fopen  →  read / write  →  (optional fseek)  →  fclose
    │                                              │
    └── always check NULL                    always close
```

1. Create / open  
2. Read or write  
3. Close  
4. (Often) seek to a position  

Always: declare `FILE *fptr`, then talk to the file through that pointer.

## Opening — `fopen`

```c
fptr = fopen("path/to/file", "mode");
if (fptr == NULL) { /* handle error */ }
```

| Mode | Meaning | If file missing |
|------|---------|-----------------|
| `r` / `rb` | Read | `NULL` |
| `w` / `wb` | Write (truncate) | Create |
| `a` / `ab` | Append | Create |
| `r+` / `rb+` | Read + write | `NULL` |
| `w+` / `wb+` | Read + write (truncate) | Create |
| `a+` / `ab+` | Read + append | Create |

`b` = binary mode (important on Windows for exact bytes).

```
  "r"  → open existing, read
  "w"  → WIPE file (or create) then write   ← dangerous if you meant append
  "a"  → write at the END (safe add-on)
```

**Gotcha:** `"w"` destroys existing content. Use `"a"` to add to the end.

## Closing — `fclose`

```c
fclose(fptr);
```

Always close when done — flushes buffers and frees the handle.

## Text I/O

Like `printf` / `scanf`, but first arg is the `FILE *`:

```c
fprintf(fptr, "%d", num);   // write
fscanf(fptr, "%d", &num);   // read
```

Also: `fgetc` / `fputc`, `fgets` / `fputs`.

## Binary I/O

```c
fwrite(&num, sizeof(struct threeNum), 1, fptr);
fread(&num, sizeof(struct threeNum), 1, fptr);
```

Args: address, size of one element, count of elements, file pointer. Good for writing whole `struct`s as bytes.

## Seeking — `fseek`

Skip to a byte offset without reading everything before it:

```
  File:  [rec0][rec1][rec2][rec3]
                    ▲
  fseek to here ────┘  (don't read rec0, rec1 first)
```

```c
fseek(fptr, offset, whence);
```

| `whence` | Offset is relative to |
|----------|------------------------|
| `SEEK_SET` | Start of file |
| `SEEK_END` | End of file |
| `SEEK_CUR` | Current cursor |

Example pattern: `fseek(fptr, -sizeof(record), SEEK_END)` then `fread` to get the **last** record.

## Minimal mental loop

```
  fopen → check NULL → fprintf/fscanf or fwrite/fread → (optional fseek) → fclose
```

## Bottom line

Files persist what RAM forgets. Pick text vs binary, pick the right **mode**, always check `fopen` and **always** `fclose`. `fseek` when you need random access instead of a full scan.
