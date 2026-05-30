---
name: Python Essentials
tags: [python, programming]
---

# `list` vs `tuple` — key difference
`list` is mutable, `tuple` is immutable (and hashable if elements are). Tuples for fixed records, lists for sequences that change.

---

# `set` vs `dict` — what they share
Both use hashing for O(1) average lookup. `set` stores unique keys; `dict` maps keys to values. Both require hashable keys.

---

# List comprehension syntax
`[expr for x in iterable if cond]`. Builds a list eagerly. Multiple `for` clauses nest left-to-right.

---

# Dict comprehension syntax
`{k: v for k, v in pairs if cond}`. Same idea but produces a `dict`.

---

# Generator expression vs list comprehension
`(x*x for x in xs)` is **lazy** — yields one at a time, no list in memory. `[x*x for x in xs]` is **eager**.

---

# What does `yield` do?
Turns a function into a **generator**: pauses execution, returns a value, resumes on next `next()` call. State preserved between yields.

---

# `*args` and `**kwargs`
`*args` collects extra positional args into a tuple. `**kwargs` collects extra keyword args into a dict.

---

# Positional-only `/` and keyword-only `*`
`def f(a, b, /, c, *, d)`: `a`,`b` positional-only; `c` either; `d` keyword-only. Markers separate the regions.

---

# Q: What's wrong with `def f(x, items=[]): items.append(x); return items`?
- [ ] Syntax error
- [x] Default list shared across all calls
- [ ] `items` is local
- [ ] `append` returns `None`, breaking return
> Default args evaluated once at def time. Use `items=None` and `if items is None: items = []`.

---

# `@decorator` desugars to what?
```python
@decorator
def f(): ...
# equivalent to:
f = decorator(f)
```

---

# Why use `functools.wraps`?
Inside a decorator's wrapper, `@wraps(func)` copies `__name__`, `__doc__`, `__wrapped__` etc. from the original, preserving introspection.

---

# Context manager protocol
A class with `__enter__(self)` and `__exit__(self, exc_type, exc, tb)`. Used by `with` statements to guarantee setup/teardown.

---

# Function-based context manager
`@contextlib.contextmanager` over a generator: code before `yield` is `__enter__`, after `yield` is `__exit__`.

---

# f-string debug suffix
`f"{x=}"` prints `x=<value>`. Great for quick debug logs.

---

# Walrus operator `:=`
Assignment expression: assigns and returns the value. `if (n := len(xs)) > 10: ...` avoids calling `len` twice.

---

# Slice with step
`s[start:stop:step]`. `s[::-1]` reverses. `s[::2]` every other element.

---

# What does `xs[-1]` give?
The **last** element. Negative indices count from the end (`-1` is last, `-2` second to last).

---

# `copy.copy` vs `copy.deepcopy`
`copy` is shallow — nested objects shared. `deepcopy` recursively copies everything. Pay the cost only when needed.

---

# Q: `a = [1]; b = a; a is b` evaluates to?
- [x] `True`
- [ ] `False`
- [ ] `None`
- [ ] raises
> `is` tests **identity** (same object). `==` tests **equality** (same value).

---

# Truthiness: which built-ins are falsy?
`None`, `False`, `0`, `0.0`, `""`, `[]`, `{}`, `()`, `set()`. Everything else truthy by default.

---

# `enumerate(xs, start=0)`
Yields `(index, value)` pairs. `for i, v in enumerate(xs):` instead of `range(len(xs))`.

---

# `zip(a, b)` behavior
Yields tuples pairing elements; stops at the **shortest** iterable. Use `itertools.zip_longest` to pad.

---

# Transpose a matrix in one line
`list(zip(*matrix))` — unpacks rows as args, zips columns together.

---

# `sorted(xs, key=...)`
`key` is a function applied to each element to derive the sort key. `sorted(words, key=len)` sorts by length. Add `reverse=True` for descending.

---

# `dict.get(k, default)`
Returns `d[k]` if present, else `default` (default `None`). Never raises `KeyError`.

---

# `dict.setdefault(k, default)`
Returns `d[k]` if present; otherwise sets `d[k] = default` **and** returns it. Useful for grouping.

---

# `collections.defaultdict(list)` — what does it do?
Auto-creates `list()` on first access of a missing key. Cleaner than `setdefault` for accumulation.

---

# `collections.Counter`
Dict subclass for counting hashables. `Counter("mississippi").most_common(2)` → `[('i', 4), ('s', 4)]`.

---

# `collections.deque`
Double-ended queue with O(1) `append`/`appendleft`/`pop`/`popleft`. Use over `list` for FIFO queues.

---

# `collections.namedtuple`
Lightweight immutable record with named fields: `Point = namedtuple('Point', 'x y')`. For richer cases use `dataclass`.

---

# `@dataclass` what does it auto-generate?
`__init__`, `__repr__`, `__eq__` from class-level annotations. Add `frozen=True` for immutability; `slots=True` for memory.

---

# Modern type hints for "list of int"
`list[int]` (3.9+). Older: `List[int]` from `typing`. For "int or None": `int | None` (3.10+) or `Optional[int]`.

---

# `pathlib.Path` over `os.path`
Object-oriented paths: `Path("a") / "b"` joins; `.read_text()`, `.exists()`, `.glob("*.py")`. Cross-platform and chainable.

---

# `__init__` vs `__new__`
`__new__` **creates** the instance (rarely overridden, mainly for immutables/metaclasses). `__init__` **initializes** an already-created instance.

---

# `__repr__` vs `__str__`
`__repr__`: unambiguous, dev-facing (`repr(x)`). `__str__`: readable, user-facing (`str(x)`, `print`). Falls back to `__repr__`.

---

# Q: `@classmethod` vs `@staticmethod`?
- [ ] Both receive `self`
- [ ] Both receive `cls`
- [x] `classmethod` gets `cls`; `staticmethod` gets nothing
- [ ] `staticmethod` gets `self`
> `classmethod` is for alternative constructors / class-level behavior; `staticmethod` is just a namespaced function.

---

# What is the GIL?
**Global Interpreter Lock**: only one thread runs Python bytecode at a time in CPython. Doesn't block I/O (released during syscalls), but limits CPU-bound multithreading.

---

# `asyncio` event loop — one-liner
A single-threaded scheduler that runs coroutines cooperatively, switching at `await` points. Great for many I/O-bound tasks.

---

# Create a virtual environment (stdlib)
`python -m venv .venv`, then `source .venv/bin/activate` (Unix) or `.venv\Scripts\activate` (Windows).

---

# `pip install -e .`
**Editable install** — installs the current package so source edits take effect without reinstalling. Reads `pyproject.toml`.

---

# Q: Which is a `set` literal?
- [ ] `{}`
- [x] `{1, 2, 3}`
- [ ] `set(1, 2, 3)`
- [ ] `[1, 2, 3]`
> `{}` is an empty **dict**. Empty set is `set()`. `set()` takes an iterable, not varargs.

---

# Difference: `range(5)` and `list(range(5))`
`range` is a lazy sequence object (cheap, indexable). `list(range(5))` materializes `[0, 1, 2, 3, 4]`.
