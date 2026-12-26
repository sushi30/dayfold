# Dayfold

A mobile-first personal feed for reading, weather, local events, and market updates.

Run `task dev` and open [Dayfold](http://127.0.0.1:8090/). You can also open `index.html` directly for an offline preview. Both use the same fictional feed with 12 cards for today and two earlier days in History.

## Feed behavior

- **For you** orders cards by rank, then puts newer cards first when ranks tie.
- **Newest first** and **Oldest first** order cards by when they entered the feed.
- **History** opens a previous day's feed. **Back to today** preserves the selected sort.

## Initial data model

One `feed_item` table is enough for the first single-user version. Each row represents a card.

| Field | Purpose |
| --- | --- |
| `id` | Stable card ID |
| `kind` | `article`, `weather`, `event`, or `market` |
| `title` | Card title |
| `summary` | Optional supporting text |
| `added_at` | Timestamp for when the card entered the feed |
| `rank` | Optional priority for **For you**. Lower ranks come first, followed by unranked cards. |
| `details` | Kind-specific values such as a temperature, event start time and price, or market change |

History selects cards by `added_at` within the chosen calendar day in the viewer's timezone. An event's start time lives in `details` and is independent of when the card appears in the feed.

## Local backend

Dayfold uses Go 1.27.2 and PocketBase 0.42.3, the same backend versions as Intent2's upstream branch. Use [Task](https://taskfile.dev/) from the repository root.

| Command | What it does |
| --- | --- |
| `task generate` | Apply the migrations to a temporary SQLite database and generate the Go record proxy and TypeScript record type. |
| `task dev` | Serve the feed preview at `http://127.0.0.1:8090/` and the PocketBase dashboard at `/_/`. |
| `task build` | Generate types and build `bin/dayfold`. |
| `task check` | Generate types, run Go tests, and run Go vet. |

On your first run, follow PocketBase's invitation link to create a local superuser. Open the dashboard at `http://127.0.0.1:8090/_/` to manage `feed_items`. Enter `added_at` when you add a record. Leave rank empty or set it to zero for unranked cards. PocketBase requires a superuser for the collection's HTTP API. The database and generated types are ignored by Git.

The [PocketBase migration](backend/pb_migrations/1710000000_feed_items.go) is the source for the schema. Generation writes `backend/internal/pbmodels/feed_items.gen.go` and `frontend/src/api/generated/feed-items.ts`. Regenerate after changing a migration. The offline HTML prototype continues to use its bundled data.

## Local MCP

Build the app with `task build`, then configure a local MCP client to launch the binary over stdio. Use absolute paths so the MCP process uses the same database as `task dev`.

```json
{
  "mcpServers": {
    "dayfold": {
      "command": "/absolute/path/to/dayfold/bin/dayfold",
      "args": ["mcp", "--dir=/absolute/path/to/dayfold/backend/pb_data"]
    }
  }
}
```

- `list_feed_items` lists cards for a local calendar day. It accepts `day` (YYYY-MM-DD), `timezone` (defaults to Europe/Berlin), `sort` (`recommended`, `newest`, or `oldest`), and `limit` (1–50).
- `get_feed_item` returns the card with the supplied `id`.

The MCP process needs local access to the database file. It can read every feed item in that database, so configure it only in clients you trust with the feed.

## Public source plan

Start with credential-free HTTPS URLs. Poll each source on its own schedule and send conditional requests when the source provides an ETag or Last-Modified header.

| Use case | Input format |
| --- | --- |
| News | RSS or Atom |
| Weather | JSON |
| Finance | JSON, with CSV if a chosen source needs it |
| Concerts | iCalendar, RSS, or JSON |

Use the source's item ID to deduplicate articles and event occurrences. For weather and market snapshots, use a stable daily key so each poll updates the day's card. Keep an item's added time separate from its publication, forecast, or event time.
