# Concurrency in Go

## Sequential

**Sequential** means tasks are executed **one after another**.

```
Task A
   ↓
Task B
   ↓
Task C
```

- One task at a time.
- Predictable execution order.
- Simple and easy to understand.

---

## Concurrency

**Concurrency** means multiple tasks make progress during the same period of time.

Tasks do **not** have to run simultaneously. The runtime switches between them.

```
Task A
   ↓
Task B
   ↓
Task A
   ↓
Task C
```

- Multiple tasks are in progress.
- Improves responsiveness.
- Does not require multiple CPU cores.

---

## Parallelism

**Parallelism** means multiple tasks are executed **at the same time**.

```
Core 1 → Task A

Core 2 → Task B

Core 3 → Task C
```

- Tasks run simultaneously.
- Requires multiple CPU cores.
- Improves performance.

---

## Comparison

| Sequential | Concurrency | Parallelism |
|------------|-------------|-------------|
| One task at a time | Multiple tasks make progress | Multiple tasks run simultaneously |
| Predictable order | Unpredictable order | Unpredictable order |
| No concurrency | May use Goroutines | May use Goroutines + Multi-core CPU |

---

## In Go

- **Goroutine** is a lightweight concurrent task.
- The **Go Scheduler** decides how Goroutines are executed.
- On a **single-core CPU**, Goroutines run **concurrently**.
- On a **multi-core CPU**, Goroutines can run **in parallel**.

```
Goroutines
     │
     ▼
Go Scheduler
     │
     ▼
CPU Core(s)
```

---

> **Concurrency is about dealing with lots of things at once.**
>
> **Parallelism is about doing lots of things at once.**
>
> — Rob Pike
