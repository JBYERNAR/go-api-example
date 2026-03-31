# 💼 Business Task — ServiceFlow MVP (Order Management + Background Jobs)

## 🎯 Goal

Build a minimal backend for a service business (e.g. carpet cleaning, cleaning service).

The system should allow operators to:
- create orders
- track order progress
- update statuses
- view orders
- simulate client notifications

Additionally, the system must support:
- background event processing (listeners)
- CLI commands
- cron jobs

Keep it simple but realistic.

---

## 🧩 Core Concept

This is a service workflow system where each order goes through a lifecycle.

---

## 📦 Entities

### Order

Fields:

- ID (int64)
- ClientName (string)
- Phone (string)
- Address (string)
- Status (enum)
- Price (int64)
- CreatedAt (time)
- UpdatedAt (time)

---

## 🔁 Order Status Flow

NEW → PICKED_UP → IN_PROGRESS → READY → DELIVERED

---

## ⚠️ Business Rules

1. Order is always created with status = NEW

2. Status can only move forward:
   - NEW → PICKED_UP
   - PICKED_UP → IN_PROGRESS
   - IN_PROGRESS → READY
   - READY → DELIVERED

3. Any invalid transition must return an error

4. DELIVERED is a final state

---

## ⚙️ Core Features

### 1. Create Order

Input:
- client name
- phone
- address
- price

Behavior:
- create order
- assign ID
- set status = NEW
- emit event: OrderCreated

---

### 2. Update Order Status

Input:
- order ID
- new status

Behavior:
- validate transition
- update status
- emit event: OrderStatusUpdated

---

### 3. Get Order By ID

---

### 4. List Orders

Support:
- limit
- offset

---

## 🔔 Notifications (Async Simulation)

Notifications must NOT be executed directly inside main logic.

Instead:

- events should be produced:
   - OrderCreated
   - OrderStatusUpdated

- a listener/worker must process them

Notification behavior:
- log message

Examples:
- \"Order #1 created for John\"
- \"Order #1 is now READY\"

---

## 🧵 Event Processing (Listeners)

Implement a simple event system:

### Requirements:

- define event types:
   - OrderCreated
   - OrderStatusUpdated

- implement event publisher

- implement listener/consumer:
   - listens for events
   - processes notifications

---

### Execution Mode:

Listeners must run as a separate process:

---

## 🖥️ CLI Commands

Implement a CLI entrypoint:

### Commands: cmd/worker

#### 1. create-order

Example: create-order --name="John" --phone="123" --address="Street" --price=1000


---

#### 2. list-orders

---

#### 3. update-status
update-status --id=1 --status=READY

---

CLI should use the same usecases as HTTP.

---

## ⏰ Cron Jobs

Implement simple scheduled tasks.

### Example Cron Job:

#### check-stuck-orders

Behavior:
- find orders in IN_PROGRESS for too long
- log warning

---

### Execution:

- cron should run inside worker process
- use ticker / timer (no external scheduler required)

---

## 📊 Example Flow

1. Create Order → NEW → event emitted
2. Listener logs notification
3. Update → READY → event emitted
4. Listener logs notification

---

## ❌ Invalid Case

DELIVERED → NEW → should return error

---

## 🚫 Constraints

DO NOT implement:

- authentication
- authorization
- real message brokers
- external APIs
- databases (use in-memory)
- complex frameworks

---

## 🎯 Expected Result

System should include:

- HTTP API
- CLI interface
- background worker (listeners)
- simple cron job
- event-driven notifications (in-memory)

The system should simulate a real production-like flow in a simplified way.