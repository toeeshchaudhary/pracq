---
name: SQL Essentials
tags: [sql, database]
---

# What does `SELECT` do?
Specifies the **columns (or expressions)** to return from a query.

---

# What does `FROM` do?
Specifies the **table(s) or subquery** the rows are read from.

---

# What does `WHERE` do?
Filters rows **before** grouping. Cannot reference aggregates directly.

---

# What does `GROUP BY` do?
Collapses rows into **groups** by the given columns so aggregates can be computed per group.

---

# What does `HAVING` do?
Filters rows **after** grouping/aggregation. Use it when the filter involves an aggregate (e.g., `HAVING COUNT(*) > 5`).

---

# What does `ORDER BY` do?
Sorts the final result set by one or more columns/expressions. `ASC` (default) or `DESC`.

---

# What do `LIMIT` and `OFFSET` do?
`LIMIT n` returns at most n rows; `OFFSET k` skips the first k rows. Used together for pagination.

---

# What does `DISTINCT` do?
Removes **duplicate rows** from the result based on the selected columns.

---

# What is the logical processing order of a SELECT query?
`FROM` → `WHERE` → `GROUP BY` → `HAVING` → `SELECT` → `DISTINCT` → `ORDER BY` → `LIMIT`.

---

# Q: Which clause filters groups (not rows)?
- [ ] WHERE
- [x] HAVING
- [ ] GROUP BY
- [ ] ORDER BY
> WHERE runs before grouping; HAVING runs after.

---

# What does `INNER JOIN` return?
Only rows where the join condition is **true in both tables**.

---

# What does `LEFT OUTER JOIN` return?
All rows from the **left** table; matching rows from the right, or `NULL` where no match exists.

---

# What does `RIGHT OUTER JOIN` return?
All rows from the **right** table; matching rows from the left, or `NULL` where no match exists.

---

# What does `FULL OUTER JOIN` return?
All rows from **both** tables; `NULL` filled in where one side has no match.

---

# What does `CROSS JOIN` return?
The **Cartesian product** — every row in A paired with every row in B. No join condition.

---

# What is a `SELF JOIN`?
A join of a table with **itself**, typically using table aliases. Useful for hierarchies (`employees.manager_id = manager.id`).

---

# Q: A `LEFT JOIN` followed by `WHERE right.id IS NULL` finds what?
- [ ] All matching rows
- [x] Left-side rows with no match on the right (anti-join)
- [ ] Right-side rows with no match on the left
- [ ] Duplicate rows
> Classic "find orphans" pattern — also called an anti-join.

---

# What is the difference between `ON` and `USING` in a join?
- `ON a.x = b.x` — fully explicit condition.
- `USING (x)` — shorthand when the join columns share a **name**; collapses to one column in `SELECT *`.

---

# What is the difference between `UNION` and `UNION ALL`?
`UNION` removes duplicates (does an implicit sort/hash). `UNION ALL` keeps duplicates — **faster**. Use `ALL` unless dedup is needed.

---

# What do `INTERSECT` and `EXCEPT` do?
- `INTERSECT` — rows present in **both** queries.
- `EXCEPT` (a.k.a. `MINUS`) — rows in the first query **but not** the second.

---

# What is a correlated subquery?
A subquery that **references columns from the outer query**, re-evaluated for each outer row. Can be slow; often rewritable as a join.

---

# What is a non-correlated subquery?
A subquery that is **independent** of the outer query — evaluated once and the result reused.

---

# What is a CTE (`WITH ...`)?
A **Common Table Expression** — a named, temporary result set valid for the duration of one query. Improves readability; can be recursive.

---

# What is a window function?
A function that computes a value **across a set of rows related to the current row** without collapsing them, via an `OVER (...)` clause.

---

# Difference between `ROW_NUMBER`, `RANK`, and `DENSE_RANK`?
- `ROW_NUMBER` — unique 1,2,3,... even on ties.
- `RANK` — ties share a rank; **gaps** follow (1,2,2,4).
- `DENSE_RANK` — ties share a rank; **no gaps** (1,2,2,3).

---

# What do `LAG` and `LEAD` do?
Window functions that return values from a **previous** (`LAG`) or **next** (`LEAD`) row in the partition, ordered by the `OVER` clause.

---

# What does `OVER (PARTITION BY x ORDER BY y)` do?
Defines the **window**: divide rows into partitions by `x`, ordered by `y` within each partition. The function runs per-partition.

---

# Q: Which window function gives 1, 2, 2, 4 on ties?
- [ ] ROW_NUMBER
- [x] RANK
- [ ] DENSE_RANK
- [ ] NTILE
> RANK leaves gaps after ties; DENSE_RANK does not.

---

# What do `COUNT(*)`, `COUNT(col)`, and `COUNT(DISTINCT col)` do?
- `COUNT(*)` — counts all rows (including NULLs).
- `COUNT(col)` — counts rows where `col IS NOT NULL`.
- `COUNT(DISTINCT col)` — counts unique non-NULL values.

---

# Why does `NULL = NULL` return `NULL` (not true)?
SQL uses **three-valued logic**: NULL means "unknown." Comparing unknown to unknown is itself unknown. Use `IS NULL` / `IS NOT NULL`.

---

# What does `COALESCE(a, b, c)` do?
Returns the **first non-NULL** argument in the list. Common default-value pattern.

---

# What does `NULLIF(a, b)` do?
Returns `NULL` if `a = b`, else returns `a`. Useful to avoid division-by-zero: `x / NULLIF(y, 0)`.

---

# Q: What does `SELECT * FROM t WHERE x = NULL` return?
- [ ] All rows where x is NULL
- [x] No rows (the condition is never TRUE)
- [ ] An error
- [ ] All rows
> `= NULL` is never TRUE. Use `x IS NULL`.

---

# Syntax for a single-row `INSERT`?
```sql
INSERT INTO t (a, b) VALUES (1, 2);
```

---

# Syntax for a multi-row `INSERT`?
```sql
INSERT INTO t (a, b) VALUES (1, 2), (3, 4), (5, 6);
```

---

# Syntax for `INSERT ... SELECT`?
```sql
INSERT INTO t (a, b) SELECT x, y FROM other WHERE ...;
```
Copies rows from another query into the target table.

---

# Syntax for `UPDATE ... WHERE`?
```sql
UPDATE t SET a = 1, b = 2 WHERE id = 7;
```
**Always include `WHERE`** unless you really mean to update every row.

---

# Syntax for `DELETE ... WHERE`?
```sql
DELETE FROM t WHERE id = 7;
```
Same warning: `DELETE FROM t` with no `WHERE` empties the table.

---

# Difference between `TRUNCATE` and `DELETE`?
- `DELETE` — row-by-row, logged, fires triggers, transactional, can use `WHERE`.
- `TRUNCATE` — fast bulk wipe, minimal logging, usually resets identity, often non-transactional or DDL-like.

---

# What does ACID stand for?
- **A**tomicity — all-or-nothing
- **C**onsistency — valid state to valid state
- **I**solation — concurrent txns don't interfere
- **D**urability — committed data survives crashes

---

# What are the four standard isolation levels?
`READ UNCOMMITTED` → `READ COMMITTED` → `REPEATABLE READ` → `SERIALIZABLE` (from weakest to strongest).

---

# Which read phenomena does each isolation level prevent?
- **Read Uncommitted** — prevents nothing (allows dirty reads).
- **Read Committed** — prevents dirty reads.
- **Repeatable Read** — also prevents non-repeatable reads.
- **Serializable** — also prevents phantom reads.

---

# Q: Which isolation level allows dirty reads?
- [x] Read Uncommitted
- [ ] Read Committed
- [ ] Repeatable Read
- [ ] Serializable
> Read Uncommitted lets you see uncommitted changes from other transactions.

---

# What do `BEGIN`, `COMMIT`, and `ROLLBACK` do?
- `BEGIN` (or `START TRANSACTION`) — start a transaction.
- `COMMIT` — persist changes.
- `ROLLBACK` — discard changes since `BEGIN`.

---

# What is a `SAVEPOINT`?
A **named checkpoint** inside a transaction. `ROLLBACK TO savepoint_name` undoes work back to that point without aborting the whole transaction.

---

# What is a B-tree index and why is it the default?
A balanced multi-way tree giving `O(log n)` lookups. Supports equality and **range** queries (`<`, `>`, `BETWEEN`, `ORDER BY`). Default for most engines.

---

# When is a hash index useful vs. a B-tree index?
Hash indexes are `O(1)` for **equality** but **cannot** do range scans or ordering. B-trees are more versatile, hence the default.

---

# What is a covering index?
An index that contains **all columns needed** by a query, so the engine answers it from the index alone — no heap/table lookup ("index-only scan").

---

# Why does column order matter in a composite index?
An index on `(a, b)` can serve queries filtering by `a`, or `a AND b`, but **not** queries filtering only by `b`. Leftmost-prefix rule.

---

# Q: You have an index on `(country, city)`. Which query can use it efficiently?
- [x] `WHERE country = 'US' AND city = 'NYC'`
- [ ] `WHERE city = 'NYC'`
- [ ] `WHERE LOWER(country) = 'us'`
- [ ] `WHERE country LIKE '%US%'`
> Composite indexes follow the leftmost-prefix rule; function calls and leading wildcards also defeat indexes.

---

# What does `EXPLAIN` do?
Shows the **query plan** the optimizer chose: join order, access methods (index/seq scan), estimated rows/cost. Essential for tuning.

---

# Difference between PRIMARY KEY, UNIQUE, and FOREIGN KEY?
- **PRIMARY KEY** — unique + NOT NULL + one per table; identifies rows.
- **UNIQUE** — unique values; allows NULLs (usually); multiple per table.
- **FOREIGN KEY** — references a key in another table; enforces referential integrity.

---

# What does `ON DELETE CASCADE` do?
When the referenced (parent) row is deleted, **child rows are automatically deleted** too.

---

# What does `ON DELETE SET NULL` do?
When the parent row is deleted, the child's foreign-key column is set to `NULL` (column must be nullable).

---

# What does `ON DELETE RESTRICT` (or `NO ACTION`) do?
**Blocks** the delete if any referencing child rows exist. The default in most databases.

---

# What is 1NF (First Normal Form)?
Every column holds **atomic values** (no repeating groups, no arrays/lists in a cell), and each row is uniquely identifiable.

---

# What is 2NF (Second Normal Form)?
In 1NF, and every non-key column depends on the **entire primary key** (no partial dependency on part of a composite key).

---

# What is 3NF (Third Normal Form)?
In 2NF, and no non-key column depends on **another non-key column** (no transitive dependency). Non-key attributes depend only on the key.

---

# What is the GROUP BY rule?
Every non-aggregated column in `SELECT` must appear in `GROUP BY` (or be functionally dependent on it). Otherwise the row's value is ambiguous.

---

# Q: What happens with `SELECT * FROM t LIMIT 10` and no `ORDER BY`?
- [ ] Always returns the first 10 inserted rows
- [x] Returns any 10 rows the engine picks; order is not guaranteed
- [ ] Throws an error
- [ ] Returns the 10 most recent rows
> Without `ORDER BY`, row order is implementation-defined and may change between runs.
