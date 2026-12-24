# 11. Database

A **database** stores information so it survives. A **table** is like a spreadsheet sheet: columns are fields, rows are records.

## 11.1 Two SQLite databases

SQLite keeps a whole database in one file.

| File | Owner | Default place |
| :--- | :--- | :--- |
| `auth.db` (change with `AUTH_DB`) | auth | the folder you start the service from |
| `todos.db` (change with `TODO_DB`) | todo | same |

In Kubernetes: `/data/auth.db` and `/data/todos.db`, each on its own volume.

## 11.2 Structure

```mermaid
erDiagram
    USERS {
        text id PK
        text email UK
        text password_hash
        text created_at
    }
    TODOS {
        text id PK
        text user_id
        text title
        text description
        text status
        text created_at
        text updated_at
    }
    USERS ||..o{ TODOS : "owns, by user_id, not enforced"
```

**What it means**

- **PK** (primary key): the unique name tag of a row.
- **UK** (unique): no two rows may have the same value.
- One user can have zero or many tasks.
- The dotted line means the link is **only a promise in the code**. The tables are in different files, so the database cannot check it. There is no **foreign key**.

### `users`

| Column | Rules |
| :--- | :--- |
| `id` | Text UUID, primary key |
| `email` | Required, unique, `COLLATE NOCASE` (capital letters A to Z are ignored) |
| `password_hash` | Required. A bcrypt fingerprint |
| `created_at` | Required. UTC text, to the second |

### `todos`

| Column | Rules |
| :--- | :--- |
| `id` | Text UUID (version 7, which grows with time), primary key |
| `user_id` | Required |
| `title` | Required (length is checked by the code) |
| `description` | Required, empty by default |
| `status` | `pending`, `in_progress` or `completed`; the database refuses other values (`CHECK`) |
| `created_at`, `updated_at` | UTC text with six decimals, so text order equals time order |

**Index** `todos_user_id_created_at` on `(user_id, created_at)`: like the index of a book, it finds one user's tasks without reading every row.

## 11.3 Migrations

A **migration** is a numbered step that changes the database structure.

- `000001_..._.up.sql` creates the table. `.down.sql` removes it.
- The files are packed inside the program (`//go:embed`).
- At every start, `migrateUp` applies missing steps. "Nothing to do" (`migrate.ErrNoChange`) counts as success.
- `golang-migrate` records the current step in its own table, `schema_migrations`.
- The service never runs the `down` step; only tests do.

## 11.4 Every query the app runs

A `?` is a blank that the library fills safely. User text is never glued into SQL, which prevents **SQL injection** (tricking the database with crafted text).

| Function | Query | When |
| :--- | :--- | :--- |
| `auth Store.CreateUser` | `INSERT INTO users (...)` | Register |
| `auth Store.UserByEmail` | `SELECT id, password_hash FROM users WHERE email = ?` | Login |
| `auth Store.Ping` | `SELECT 1 FROM users LIMIT 1` | Health |
| `todo Store.Create` | `INSERT INTO todos (...)` | Create |
| `todo Store.Get` | `SELECT ... WHERE id = ? AND user_id = ?` | Read |
| `todo Store.List` | `SELECT ... WHERE user_id = ? AND (? = '' OR status = ?) ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?` | List |
| `todo Store.Update` | `UPDATE todos SET title = COALESCE(?, title), ... WHERE id = ? AND user_id = ? RETURNING ...` | Change |
| `todo Store.Delete` | `DELETE FROM todos WHERE id = ? AND user_id = ?` | Delete |
| `todo Store.Ping` | `SELECT 1 FROM todos LIMIT 1` | Health |

`COALESCE(?, title)` means "use the new value, or keep the old one if none was sent".

`Ping` runs a real query because a simple connection check would not touch the file.

## 11.5 Valkey (not a main database)

Valkey keeps only counters.

| Command | Meaning |
| :--- | :--- |
| `INCR key` | Add 1 |
| `EXPIRE key 60 NX` | Start a 60-second countdown, only if none is running |
| `PTTL key` | How many milliseconds are left |

The three are sent as one **transaction** (all together), so a counter can never be left without an end time. In Kubernetes, Valkey has no volume: a restart resets all counts.

## 11.6 Limits of this design

- SQLite with one connection handles one database action at a time.
- Only one copy of each service can run.
- There is no backup and no encryption of the database files.
