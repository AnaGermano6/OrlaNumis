# Bulk Operations

> Select several coins to add them to a set, give them a grade, theme, rarity or presentation, put them on the trade list, or delete them in one go.

## Overview

Use select mode in the coin gallery to apply the same action to several coins without opening each detail page.

## Key Features

- **Select mode** — Choose **Select coins** in the title bar (or **Select** in the installed app), then pick one or more coins. **Select all** and **Deselect all** work on the current page.
- **Banknotes** — **Select banknotes** in the Banknote gallery works the same way; **Select all** takes every banknote listed.
- **Add to set** — Adds the selected coins to one of your standard sets.
- **Set grade** — Gives the selected coins (or banknotes) one grade, chosen from the list of grades and finishes (banknotes: their grades, *P* included), or *No grade* to take it away.
- **Set theme** — Gives them one of the themes of Admin › Coin Properties, or *No theme*.
- **Set rarity** — Gives them one rarity (Common to Extremely rare, as in the forms), or *No rarity*.
- **Set presentation** — Coins only (banknotes have none): loose, coincard, capsule, flip, proof set, blister or certified, or *No presentation*.
- **Trade list** — *Add to the trade list* offers them to trade, even those held only once: they go on the trade list with all their copies (a coin held more than once is there anyway, with its copies beyond the first). *Take off the trade list* stops offering them. A toast says how many changed; the trade list's own mark has an × that takes it away. Wishlist items are never offered.
- **Delete** — Deletes the selected coins, after confirmation.
- **Installed-app friendly** — The action bar stays at the bottom of the screen, within reach.

The API behind it is `POST /api/coins/bulk`, with the actions `set`, `delete`, `export` (the selected coins as data), `grade`, `theme`, `rarity` and `presentation` (with `value`; an empty value takes it away) and `trade` (`value` `"true"` or `"false"`). A coin offered to trade has `forTrade`. Only your own coins change; the answer says how many (`affected`).

## Related Features

- [Collection Management](collection-management.md)
- [Coin Sets](coin-sets.md)
- [Coin Details](coin-details.md)
