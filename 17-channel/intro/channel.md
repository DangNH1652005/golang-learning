
# Channel in Go

## What is a Channel?

A **Channel** is a communication mechanism that allows **goroutines to send and receive data safely**.

Think of it as a **bridge** or **pipe** between goroutines.

```
Goroutine A  --->  Channel  --->  Goroutine B
```

---

## Two Types of Channels

### 1. Unbuffered Channel

**Definition**

A channel with **no storage**. Data can only be sent when another goroutine is ready to receive it.

**Key Characteristics**

* No buffer.
* Sender and receiver must meet at the same time.
* Used for synchronization between goroutines.

**Analogy**

Like **handing an object directly to another person**. If they are not ready to take it, you must wait.

---

### 2. Buffered Channel

**Definition**

A channel with a fixed-capacity buffer that can temporarily store data.

**Key Characteristics**

* Has a buffer with limited capacity.
* Sender can continue until the buffer becomes full.
* Receiver can read the data later.
* Useful for queues and producer-consumer patterns.

**Analogy**

Like **putting items into a box**. As long as the box is not full, you can keep adding items even if no one has taken them yet.

---

## Comparison

| Unbuffered Channel        | Buffered Channel                          |
| ------------------------- | ----------------------------------------- |
| No buffer                 | Has a buffer                              |
| Sender waits for receiver | Sender waits only when the buffer is full |
| Strong synchronization    | More asynchronous communication           |
| Best for synchronization  | Best for queues, workers, and pipelines   |

---

## When to Use

**Unbuffered Channel**

* Synchronizing goroutines.
* Waiting for a task to finish.
* Passing data immediately.

**Buffered Channel**

* Worker pools.
* Task queues.
* Logging.
* Producer-consumer systems.
* Background processing.

---

## Quick Summary

* **Channel**: A safe way for goroutines to communicate.
* **Unbuffered Channel**: Direct handoff (sender and receiver meet at the same time).
* **Buffered Channel**: Temporary storage (sender can send first, receiver reads later until the buffer is full).
