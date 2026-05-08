# GBase8s Type Mapping

This document describes how GBase 8s data types are mapped to Go types in this driver.

---

# 🧠 Overview

* All types follow `database/sql` conventions
* Nullable types should use `sql.NullXXX`
* Some GBase-specific types have limitations (see below)

---

# 🔤 Character Types

| GBase Type   | Go Type |
| ------------ | ------- |
| CHAR(n)      | string  |
| CHARACTER(n) | string  |
| NCHAR(n)     | string  |

### Variable Length

| GBase Type           | Go Type |
| -------------------- | ------- |
| VARCHAR(n)           | string  |
| CHARACTER VARYING(n) | string  |
| NVARCHAR(n)          | string  |
| VARCHAR2(n)          | string  |
| NVARCHAR2(n)         | string  |

### Large String

| GBase Type | Go Type |
| ---------- | ------- |
| LVARCHAR   | string  |

---

# 📦 JSON

| GBase Type | Go Type         |
| ---------- | --------------- |
| JSON       | []byte / string |


---

# 📦 Binary / Large Object

| GBase Type | Go Type         |
| ---------- | --------------- |
| BLOB       | []byte          |
| BYTE       | []byte          |
| CLOB       | string / []byte |
| CLOB2      | string / []byte |
| TEXT       | string          |

⚠️ Notes: CLOB may consume large memory (no streaming yet)

---

# 🔢 Integer Types

| GBase Type | Go Type |
| ---------- | ------- |
| SMALLINT   | int16   |
| INTEGER    | int32   |
| BIGINT     | int64   |
| INT8       | int64   |

---

# 🔁 Auto Increment

| GBase Type | Go Type |
| ---------- | ------- |
| SERIAL     | int32   |
| SERIAL8    | int64   |
| BIGSERIAL  | int64   |

---

# 💰 Numeric Types

| GBase Type | Go Type          |
| ---------- | ---------------- |
| DECIMAL    | string / float64 |
| NUMERIC    | string / float64 |
| MONEY      | float64          |

⚠️ Recommendation: Use `string` for precision-sensitive values

---

# 🌊 Floating Point

| GBase Type       | Go Type |
| ---------------- | ------- |
| SMALLFLOAT       | float32 |
| REAL             | float32 |
| FLOAT            | float64 |
| DOUBLE PRECISION | float64 |

---

# 📅 Date & Time

## DATE

| GBase Type | Go Type   |
| ---------- | --------- |
| DATE       | time.Time |

---

## DATETIME

Supported:

| GBase Type                   | Go Type   |
| ---------------------------- | --------- |
| DATETIME YEAR TO YEAR        | time.Time |
| DATETIME YEAR TO MONTH       | time.Time |
| DATETIME YEAR TO DAY         | time.Time |
| DATETIME YEAR TO MINUTE      | time.Time |
| DATETIME YEAR TO FRACTION(1) | time.Time |
| DATETIME YEAR TO FRACTION(3) | time.Time |
| DATETIME YEAR TO FRACTION(5) | time.Time |


---

## TIMESTAMP

| GBase Type   | Go Type   |
| ------------ | --------- |
| TIMESTAMP    | time.Time |
| TIMESTAMP(0) | time.Time |
| TIMESTAMP(1) | time.Time |
| TIMESTAMP(3) | time.Time |
| TIMESTAMP(5) | time.Time |
| TIMESTAMP(6) | time.Time |

⚠️ Notes:
* `TIMESTAMP` default precision behaves like FRACTION(5)
* `TIMESTAMP(0)` → second precision only ✅ supported

---

# ❌ Unsupported Types

| Type           | Status          |
| -------------- | --------------- |
| INTERVAL       | ❌ Not supported |
| SET / MULTISET | ❌               |
| ROW            | ❌               |

---

# ⚠️ Important Notes

## 1. JSON Handling

* Returned as raw bytes
* No automatic struct mapping

---

## 2. Large Objects

* Fully loaded into memory
* Streaming support planned

---

## 3. Time Parsing

Requires DSN option:

```go id="time1"
?parseTime=true
```

---


# 📌 Roadmap

* [ ] INTERVAL support
* [ ] LOB streaming
* [ ] JSON struct decode



---
