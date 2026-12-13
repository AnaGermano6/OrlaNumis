# Bulk Operations

> Select several coins to add them to a set, give them a grade or a theme, or delete them in one go.

## Overview

Use select mode in the coin gallery to apply the same action to several coins without opening each detail page.

## Key Features

- **Select mode** — Choose **Select coins** in the title bar (or **Select** in the installed app), then pick one or more coins. **Select all** and **Deselect all** work on the current page.
- **Banknotes** — **Select banknotes** in the Banknote gallery works the same way; **Select all** takes every banknote listed.
- **Add to set** — Adds the selected coins to one of your standard sets.
- **Set grade** — Gives the selected coins (or banknotes) one grade, chosen from the list of grades and finishes (banknotes: their grades, *P* included), or *No grade* to take it away.
- **Set theme** — Gives them one of the themes of Admin › Coin Properties, or *No theme*.
- **Delete** — Deletes the selected coins, after confirmation.
- **Installed-app friendly** — The action bar stays at the bottom of the screen, within reach.

The API behind it is `POST /api/coins/bulk`, with the actions `set`, `delete`, `export` (the selected coins as data), `grade` and `theme` (with `value`; an empty value takes it away). Only your own coins change; the answer says how many (`affected`).

## Related Features

- [Collection Management](collection-management.md)
- [Coin Sets](coin-sets.md)
- [Coin Details](coin-details.md)
