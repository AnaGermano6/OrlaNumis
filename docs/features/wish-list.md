# Wish List

> Track coins you'd like to acquire, search for real listings via AI, verify availability, and convert purchases to your collection.

## Overview

The Wish List helps collectors systematically track and acquire coins. It integrates AI-powered dealer discovery, automatic availability checking, and seamless conversion to owned coins when acquired.

## Core Functionality

### Creating Wishlist Coins

#### Manual Entry
1. Create a new coin and toggle the **Wishlist** flag
2. Coin appears in the Wish List view instead of main collection
3. Add images, notes, and target price information

#### AI Discovery
1. Navigate to **Wish List → Find Coins**
2. Open the AI agent chat drawer
3. Describe coins you're looking for (e.g., "Roman silver denarii of Julius Caesar under $500")
4. Agent searches dealer sites and returns structured suggestions
5. Each result shows: image, metadata, estimated price, source link
6. Click **Add to Wishlist** to import with one click

#### Coin Lookup
1. Navigate to **Wish List → Lookup Coin**
2. Take or upload photos of a coin or certification slab
3. Review extracted details, NGC verification links, or Numista fallback matches
4. Click **Add to Wishlist** to create a wishlist coin with captured photos and structured references

### Viewing Your Wish List

- **Dedicated Gallery** — Separate view from main collection
- **Search and Sort** — Full-text search, sorting by price/date
- **Status Indicators** — Show if coin is actively listed, unavailable, or unknown
- **Price Tracking** — Note current asking prices and compare over time
- **Lookup Saves** — Coins saved from Coin Lookup include captured photos and generated NGC or Numista references

## Sharing the Lists

**Share List** on the wishlist page, and on the collection overview's duplicates to trade, makes a file to send to other collectors:

- **Which list:** the trade list (coins and banknotes held more than once, with how many there are to spare, and those offered to trade from the galleries, with all their copies), what you are looking for (the wishlist), or both.
- **PDF or CSV:** a PDF on A4 pages, light for printing, with a small photo of each item, its name, country, face value, year, grade and catalogue references; or a CSV for a spreadsheet, one row per item with the list it is on and its Numista page (";" between fields in Portuguese, as Excel there expects, "," in English).
- **In the app's language,** sorted by country, year and name.
- **Values** (the current value, in the collection currency) only when **Include the values** is ticked.
- **Contact:** an e-mail or phone typed there is printed at the top of the PDF; it is not stored.


### Availability of the Listings

A wishlist coin added from a dealer's page keeps the page's link. The
scheduled availability check (below) visits each link and marks the coin.
It needs no AI:

1. A page that no longer exists (HTTP 404 or 410) is unavailable.
2. The product data shops put in their pages (schema.org's `InStock`,
   `OutOfStock`, `SoldOut`… in JSON-LD or microdata, or Open Graph's
   `product:availability`) decides it, whatever the page's language; a page
   whose data says both is left to the next steps.
3. Otherwise its words: sold ("Sold", "Esgotado", "Agotado", "Épuisé",
   "Ausverkauft", "sem stock", "rupture de stock"…) or for sale ("Add to
   cart", "Adicionar ao carrinho", "Añadir al carrito", "Ajouter au panier",
   "In den Warenkorb"…), in English, Portuguese, Spanish, French and German.
4. A page with none of them is unknown; with an AI set up, the AI reads those.

The check sends no alerts: the result is the mark on the wishlist coin.

- ✅ **Green dot** — Listing is active and available
- ❌ **Red "Unavailable"** — Listing is sold or removed
- ⚠️ **Amber dot** — Status unknown; AI agent may provide additional analysis

### Automatic Availability Checks

**Admin Configuration** (`Admin → Availability Checks`):
- **Enable/Disable** — Turn automatic checks on/off
- **Schedule** — Daily start time (e.g., 2:00 AM)
- **Repeat Interval** — Minutes between checks (e.g., every 120 minutes)
- **Run History** — View past checks with per-coin drill-down
  - URL checked
  - Status (Available/Unavailable/Unknown)
  - Reason (HTTP code, keyword match, AI analysis)
  - Whether AI agent was used for ambiguous results

### Dismissing Results

- Click **Dismiss** on unavailable coins to clear the status indicator
- Dismissed coins remain in wishlist but status is hidden

## Purchase Workflow

### Move to Collection

1. Find the coin you've acquired in your Wish List
2. Click **Purchase** or **Move to Collection**
3. A styled modal prompts for:
   - **Purchase Price** — Amount paid
   - **Purchase Date** — When acquired
   - Optional: **Dealer/Source**

4. Click **Confirm**
5. Coin moves to main collection with purchase data
6. Edit page opens to add images, detailed notes, and provenance

### Added to the Collection Another Way

A coin added to the collection as a new coin (Add Coin, a release, the
Numista catalog, AI Assist) may still be on the wish list. Once it is saved,
Orla Numis looks for it there (by its Numista type, its official photo, or the
same year and name) and asks whether to take it off: **Take it off** deletes
the wishlist coin, **Keep on the wishlist** leaves it. A release the
collection has keeps its heart while it is on the wish list, so it can be
taken off from the releases too.

## AI Coin Search Agent

### Using the Agent

1. Click **Find Coins** from the Wish List page
2. Chat drawer opens with AI agent
3. Describe what you're looking for:
   - "Roman silver coins of Julius Caesar"
   - "Greek silver tetradrachms from Athens"
   - "Byzantine gold coins from the 6th century"

### Agent Workflow

The agent uses a multi-team pipeline:

1. **Search Team** — Searches dealer sites, auction listings, and catalogs
2. **Fetch Team** — Retrieves detailed information (images, specs, prices)
3. **Format Team** — Structures results with coin metadata
4. **Candidate References** — Includes structured catalog references (KM, Pick, Numista numbers)

### Agent Responses

Each result includes:
- **Image** — Fetched from listing (or auto-extracted via og:image meta tag)
- **Name & Metadata** — Denomination, ruler, era, category
- **Material** — Gold, silver, bronze, etc.
- **Estimated Price** — Dealer asking price or market estimate
- **Source Links** — Direct link to the listing
- **Catalog References** — Structured references (catalog, volume, number, URI)
- **Add to Wishlist** — One-click import with all metadata

### Streaming Responses

- Responses stream in real-time via Server-Sent Events (SSE)
- Progressive text display with status indicators
- See which agent team is active (searching, fetching, formatting)

## Auto-Image Extraction

When importing a wishlist coin from search results:

1. System attempts to extract primary image using `og:image` meta tag
2. Falls back to agent-provided image URL if meta tag scraping fails
3. Image is downloaded and attached to the coin
4. Falls back to manual entry if auto-extraction fails

### Manual Image Entry

If auto-extraction misses an image:
1. Go to the coin detail page
2. Click **Paste Image URL** in the Images section
3. Provide the image URL
4. System downloads and attaches the image

## Saved Conversations

- **Save Chat** — Save search conversations for later reference
- **Access Saved Chats** — `Settings → Conversations`
- **Reopen Chats** — Click to continue previous conversation
- **Delete Chats** — Remove conversations you no longer need

## Wish List Statistics

- **Count** — Total coins in wish list
- **Total Estimated Cost** — Sum of estimated prices (if available)
- **Availability Status** — % available / unavailable / unknown
- **Most Expensive** — Highest-priced wishlist coin

## Configuration

### User Preferences
- None — Wish List uses same settings as main collection (view, sort, filters)

### Admin Settings (`Admin → AI Configuration`)
- **AI Provider** — Choose Anthropic Claude or Ollama
- **Web Search** — Anthropic has built-in web search; Ollama requires SearXNG
- **Search Agent Prompt** — Customize the agent's system prompt

## API Endpoints

```
GET    /api/coins?status=wishlist   # List wishlist coins
POST   /api/coins                   # Create wishlist coin with status
PUT    /api/coins/:id               # Update wishlist coin details
DELETE /api/coins/:id               # Remove wishlist coin
POST   /api/coins/:id/purchase      # Move to collection with purchase info

PUT    /api/coins/:id/listing-status    # Update/dismiss listing status
GET    /admin/availability-runs         # Admin: view check history
GET    /admin/availability-runs/:id     # Admin: view details of one run

```

## Related Features

- [Collection Management](collection-management.md) — Browse owned coins
- [Coin Details](coin-details.md) — Full metadata for each coin
- [AI Coin Search Agent](ai-search-agent.md) — Deep dive on agent capabilities
- [Collection Statistics](statistics.md) — Portfolio analytics

## See Also

- [AI Coin Search Agent](ai-search-agent.md) — How the search agent works
