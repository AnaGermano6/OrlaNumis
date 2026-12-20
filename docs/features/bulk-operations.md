# Bulk Operations

> Select several coins to add them to a set, give them a grade, theme, rarity or presentation, put them on the trade list, or delete them in one go.

## Overview

Use select mode in the coin gallery to apply the same action to several coins without opening each detail page.

## Key Features

- **Select mode** — Choose **Select coins** in the title bar (or **Select** in the installed app), then pick one or more coins. **Select all** and **Deselect all** work on the current page.
- **The whole search** — When the search (or the filters) finds more than a page, **Select this page** takes the page and **Select all N coins** every coin it finds, on every page (at most 5000 at once; past that, the first 5000, said in a toast).
- **Banknotes** — **Select banknotes** in the Banknote gallery works the same way; **Select all** takes every banknote listed (and, past the 2000 listed, **Select all N banknotes** every one the search finds).
- **Add to set** — Adds the selected coins to one of your standard sets.
- **Set grade** — Gives the selected coins (or banknotes) one grade, chosen from the list of grades and finishes (banknotes: their grades, *P* included), or *No grade* to take it away.
- **Set theme** — Gives them one of the themes of Admin › Coin Properties, or *No theme*.
- **Set rarity** — Gives them one rarity (Common to Extremely rare, as in the forms), or *No rarity*.
- **Set presentation** — Coins only (banknotes have none): loose, coincard, capsule, flip, proof set, blister or certified, or *No presentation*.
- **Trade list** — *Add to the trade list* offers them to trade, even those held only once: they go on the trade list with all their copies (a coin held more than once is there anyway, with its copies beyond the first). *Take off the trade list* stops offering them. A toast says how many changed; the trade list's own mark has an × that takes it away. Wishlist items are never offered.
- **Delete** — Deletes the selected coins, after confirmation.
- **Asked first** — A change of 20 coins (or banknotes) or more at once asks first, saying what changes ("Vai alterar 455 moedas de uma vez (Tema: Desporto)…"). Fewer change at once.
- **Undo** — After a change (a set, grade, theme, rarity, presentation, monetary system, mint, face value, country, material or the trade list), a toast says how many changed and offers **Anular** for 10 seconds: it puts back what each one had (another grade, no theme…), or takes out of the set only those the change added. Only the last bulk change can be undone, once, within 10 minutes; the server keeps it in memory, so a restart forgets it. Deleting is not undone (it asks first, whatever the number).
- **Selection and search** — Another search or filter lets go of the coins selected for the one before, so an action never reaches coins out of sight; another page keeps them, to select across pages.
- **Installed-app friendly** — The action bar stays at the bottom of the screen, within reach.

The API behind it is `POST /api/coins/bulk`, with the actions `set`, `delete`, `export` (the selected coins as data), `grade`, `theme`, `rarity`, `presentation`, `monetarySystem`, `mint`, `denomination`, `country` and `material` (with `value`; an empty value takes it away; a mint links each coin to the mint location it names, as a coin saved with it is; Stats › Health › Complete data sends the face values, countries and materials) and `trade` (`value` `"true"` or `"false"`). A coin offered to trade has `forTrade`. Only your own coins change; the answer says how many (`affected`). It takes at most 200 coins per request: the app sends a larger selection 200 at a time and adds up what changed. With an `undoKey` (the same for every request of one change), the set and value actions answer `undoable`, and `POST /api/coins/bulk/undo` with that key puts back what the change replaced (410 when it is no longer the last one, or older than 10 minutes). `GET /api/coins/ids` takes the same filters as `GET /api/coins` and gives the ids of every coin they keep (`ids`, at most 5000) and how many there are (`total`).

## Related Features

- [Collection Management](collection-management.md)
- [Coin Sets](coin-sets.md)
- [Coin Details](coin-details.md)
