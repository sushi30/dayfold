# Dayfold

A mobile-first personal feed for reading, weather, local events, and market updates.

Open `index.html` in a browser to try the prototype. It runs offline with fictional content. The demo has 12 cards for today and two earlier days in History.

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
