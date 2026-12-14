# Admin Settings

> Configure AI providers, manage users, set up integrations and schedules, and watch security and health.

## Overview

Administration is available to admins only. The first registered user is assigned admin automatically. The tabs are grouped into **Configuration** (Users, AI, System, Coin Properties, Catalogs) and **Operations** (Security, Schedules, Health, Logs).

## Users

- View all registered users, their role and creation date
- Edit a user, change their role, reset their password
- Unlock a user locked out after failed sign-ins
- Delete a user account (with confirmation)

## AI Configuration

**Provider Selection:**
- Choose **Anthropic Claude** (recommended) or **Ollama**
- AI features stay unavailable until a provider is configured

**Anthropic Setup:**
1. Get an API key: [console.anthropic.com](https://console.anthropic.com/)
2. Paste it into **Anthropic API Key**
3. Pick the model (the list comes from the API)
4. (Optional) Customize the agent prompts. The built-in ones are written for this collection (euro coins, escudos and réis, world coins and banknotes) and answer in European Portuguese; **Revert to Default** brings one back

**Ollama Setup:**
1. Run Ollama: `ollama serve`
2. Set **Ollama URL** (default: http://localhost:11434)
3. Set the **Vision Model** (default: llava)
4. Set the timeout (default: 300s)
5. Set the **SearXNG URL** for web search (default: http://localhost:8888)

## System

- **Public App URL** — the full browser URL of the app, used in outbound links
- **Log Level** — trace, debug, info, warn, error
- **Search Sources** — the dealer and auction hostnames the coin search, wishlist alerts and auction search may use
- **Numista** — the API key, lookup limits, operational health, and the requests made this month against the monthly limit (`NumistaMonthlyLimit`, 2,000 by default). From 90% of the limit, background requests (catalogue searches, market values, country filling) wait for the next month; your own lookups go on. The check of the coins' empty fields lists what Numista has for them; **Completar N moedas**, at the top beside **Verificar de novo**, fills them.
- **Coin Copilot (beta)** — enable the read-only multi-step assistant, its limits, and the hand-off to Deep Analysis
- **Deep Analysis** — enable the background identification workflow and set its limits
- **Collection currency** — the currency every value is kept and shown in

## Coin Properties

- **Themes** — one theme per line: what a coin or banknote shows or celebrates, chosen in the forms (a coin may have none). The defaults are `Sport`, `Fauna`, `Flora`, `People`, `Architecture`, `History`, `Art`, `Science`, `Navigation`, `Transport` and `Europe`, named in Portuguese by the app (Desporto, Fauna, Flora, Personalidades, Arquitetura…). The category (`Modern`/`Other`) is no longer shown: the coins keep it, and the API still takes it.
- **Eras** — one era per line. The defaults are `ancient`, `medieval` and `modern`; the coin form adds *Unspecified*.
- **How to show the era** (`CoinEraDisplay`) — *Period in place of the era* (`period`, the default): the statistics count the coins by each country's period and the heat map is period × theme, and the era is not shown; *Show the era* (`era`): the era is in the forms, the coin's page, the filters, the map and the statistics; *Hide the era* (`hidden`): it is shown nowhere. The coins keep their era whatever the choice. `/api/coin-options` gives it to every user as `eraDisplay`.
- Each option shows how many coins (of every user, the wishlist's too) have it. When an option some coins have is renamed or taken out, a row asks where those coins go: to one of the options (a single option out and a single new one in is taken as a rename and chosen already), to *No theme* or, for an era, to *Unspecified*, or nowhere. The coins move once the list is saved, without changing their update time.
- **Portuguese names** — a name per option, shown instead of the value when the site is in Portuguese
- **Custom Locations** — global mint coordinates and aliases used by the mint map

## Catalogs

Manage the catalog definitions used by structured references:

- Catalog labels and metadata
- Catalogs that require a volume (none of the built-in ones, which are for modern coins and banknotes)
- The same rules apply to create and edit validation

## Security

- **Security Overview** — failed sign-ins, locked accounts and recent events
- **Public-Facing Readiness** — checks to run before exposing the app outside a home network (trusted proxies, CORS, public URL, registration, internal tokens)
- **Security Events** — filter by type, user, IP and date
- **Locked Users** — unlock accounts
- **Registration** — shown in the readiness checks. The `RegistrationMode` setting is `closed` by default: after the first user, new accounts are refused unless it is `open`.

Repeated password failures from one IP block that IP for a while automatically.

## Schedules

Background jobs, with their start time read in the **Schedule Time Zone**:

- **Wishlist Availability Check** — checks the wish list's listing URLs, with run history and a manual run
- **Collection Valuation** — scheduled valuation runs, manual trigger and cancellation; shown only when the AI is set up, since it asks the AI for every coin
- **Automatic Full Backup** — the daily backup of the whole database and every upload: on or off, start time, and how many automatic backups to keep (7 by default). See [Data Import/Export](import-export.md).

## Health

Aggregate collection health across all users: median score, items scoring below 60 and the most common missing fields among them. The score is the one of Statistics → Health (see [Collection Statistics](statistics.md#health)); with a single user both show the same collection.

## Logs

- The latest logs of the app and of the AI service, as they occur
- Warnings and errors are kept in the database (the last 500), so they are still shown after the app restarts; an entry of another day shows its date
- Filter by level: a level shows it and those above it (*WARN and above* shows the warnings and the errors)
- Auto-refresh
- Export to a text file (`orlanumis-logs-<date>.log`)

## API Endpoints

```
GET    /admin/users                       # List users
PUT    /admin/users/:id/role              # Update a user's role
POST   /admin/users/:id/reset-password    # Reset a password
POST   /admin/users/:id/unlock            # Unlock a user
DELETE /admin/users/:id                   # Delete a user

GET    /admin/settings                    # All settings
GET    /admin/settings/defaults           # Default settings
PUT    /admin/settings                    # Update settings
POST   /admin/collection-currency         # Change the collection currency
GET    /admin/coin-properties/usage       # Coins by category, theme and era
POST   /admin/coin-properties/move        # Move the coins of a category, theme or era to another

GET    /admin/logs                        # Application logs (?level= that level and above)
GET    /admin/test-anthropic              # Test the Anthropic connection
GET    /admin/test-searxng                # Test the SearXNG connection
GET    /admin/numista/health              # Numista operational health

GET    /admin/security/summary            # Security overview
GET    /admin/security/events             # Security events
GET    /admin/security/exposure-check     # Public-facing readiness

GET    /admin/availability-cycles         # Availability check history
POST   /admin/availability/run            # Run an availability check now
GET    /admin/valuation-runs              # Valuation run history
POST   /admin/valuation-runs/trigger      # Run a valuation now
POST   /admin/valuation-runs/:id/cancel   # Cancel a valuation run

GET    /admin/backups                     # Full backups
POST   /admin/backups                     # Make a full backup now
PUT    /admin/backups/upload              # Import a full backup
GET    /admin/backups/:name               # Download a full backup
DELETE /admin/backups/:name               # Delete a full backup
POST   /admin/backups/:name/restore       # Restore a full backup

GET    /admin/health/summary              # Collection health summary
```

The complete list is in [`docs/openapi.json`](../openapi.json).

## Security Notes

- The first registered user becomes an admin automatically
- Admins can promote and demote other users
- Secrets such as provider keys are write-only once saved
- Most settings apply to the whole instance; personal preferences stay in each user's settings

See also: [AI Coin Analysis](ai-analysis.md), [Coin Lookup](coin-lookup.md), [Authentication](../authentication.md)
