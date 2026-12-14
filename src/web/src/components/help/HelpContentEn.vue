<template>
  <section class="card min-w-0 overflow-hidden">
    <h2 class="mb-2">Beginner's Guide to Coin Collecting</h2>
    <p class="mb-6 text-body text-text-secondary">
      Everything you need to know to start collecting coins with confidence.
    </p>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim" open>
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Getting Started in the App</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>If this is a new account, you can open this guide from the first-login prompt or anytime in <strong>Settings → Help</strong>.</p>

        <h4>Recommended First Steps</h4>
        <ol>
          <li>Create your account and open <strong>Settings → Backups</strong>.</li>
          <li>Download the <strong>CSV Template</strong>.</li>
          <li>Fill in your coins in spreadsheet software (Excel, Google Sheets, Numbers), then export as CSV.</li>
          <li>Import the CSV from <strong>Settings → Backups → Import</strong>.</li>
          <li>Review imported coins and upload photos from each coin detail page.</li>
        </ol>

        <h4>CSV Columns</h4>
        <p>Only <code>name</code> is required. All other fields are optional.</p>
        <table>
          <thead>
            <tr><th>Column</th><th>Type</th><th>Notes</th></tr>
          </thead>
          <tbody>
            <tr><td><code>name</code></td><td>text</td><td>Required</td></tr>
            <tr><td><code>theme</code></td><td>text</td><td>One of the themes the admin configures in Admin › Coin Properties (defaults: Sport, Fauna, Flora, People, Architecture, History, Art, Science, Navigation, Transport, Europe). Also accepted as <code>tema</code>.</td></tr>
            <tr><td><code>material</code></td><td>text</td><td>Gold, Silver, Billon, Electrum, Copper, Bronze, Aluminium bronze, Brass, Nickel brass, Nordic gold, Copper-nickel, Nickel, Bimetallic, Aluminium, Zinc, Stainless steel, Plated steel, Other</td></tr>
            <tr><td><code>denomination</code>, <code>ruler</code>, <code>mint</code>, <code>grade</code></td><td>text</td><td>Free text fields</td></tr>
            <tr><td><code>era</code></td><td>text</td><td>One of your admin-configured eras (defaults: <code>ancient</code>, <code>medieval</code>, <code>modern</code>). Put the coin's actual dates in <code>ruler</code> or <code>notes</code> — an era outside your configured list will not match era filters.</td></tr>
            <tr><td><code>weightGrams</code>, <code>diameterMm</code>, <code>purchasePrice</code>, <code>currentValue</code></td><td>number</td><td>Use decimal values. <code>currentValue</code> defaults to <code>purchasePrice</code> when left blank.</td></tr>
            <tr><td><code>purchaseDate</code></td><td>date</td><td>Use <code>YYYY-MM-DD</code></td></tr>
            <tr><td><code>isWishlist</code></td><td>boolean</td><td>Use true/false</td></tr>
            <tr><td><code>purchaseLocation</code>, <code>vendorSku</code>, <code>vendorInvoice</code></td><td>text</td><td>Acquisition bookkeeping</td></tr>
            <tr><td><code>obverseInscription</code>, <code>reverseInscription</code>, <code>obverseDescription</code>, <code>reverseDescription</code>, <code>rarityRating</code></td><td>text</td><td>Attribution detail, if you already have it</td></tr>
            <tr><td><code>notes</code>, <code>referenceUrl</code>, <code>referenceText</code></td><td>text</td><td>Optional metadata (legacy reference fallback fields)</td></tr>
          </tbody>
        </table>

        <h4>Column Aliases</h4>
        <p>If your spreadsheet already uses different headings, the import accepts these instead of renaming them:</p>
        <table>
          <thead>
            <tr><th>Column</th><th>Also accepted</th></tr>
          </thead>
          <tbody>
            <tr><td><code>name</code></td><td><code>coinName</code>, <code>title</code></td></tr>
            <tr><td><code>ruler</code></td><td><code>emperor</code>, <code>issuer</code></td></tr>
            <tr><td><code>era</code></td><td><code>date</code></td></tr>
            <tr><td><code>weightGrams</code>, <code>diameterMm</code></td><td><code>weight</code>/<code>weight_g</code>, <code>diameter</code>/<code>diameter_mm</code></td></tr>
            <tr><td><code>grade</code></td><td><code>condition</code></td></tr>
            <tr><td><code>purchasePrice</code>, <code>currentValue</code></td><td><code>pricePaid</code>, <code>estimatedValue</code></td></tr>
            <tr><td><code>purchaseDate</code></td><td><code>acquiredDate</code></td></tr>
            <tr><td><code>purchaseLocation</code></td><td><code>store</code>, <code>dealer</code></td></tr>
            <tr><td><code>vendorSku</code>, <code>vendorInvoice</code></td><td><code>sku</code>/<code>vendorCode</code>, <code>invoice</code>/<code>invoiceNumber</code></td></tr>
            <tr><td><code>rarityRating</code></td><td><code>reference</code>, <code>catalogReference</code></td></tr>
            <tr><td><code>referenceUrl</code></td><td><code>url</code></td></tr>
            <tr><td><code>isWishlist</code></td><td><code>wishlist</code></td></tr>
          </tbody>
        </table>
        <p>Rows with no <code>name</code> are skipped, and the import reports how many it skipped.</p>

        <h4>CSV Example</h4>
        <pre>name,theme,material,denomination,ruler,era,mint,weightGrams,diameterMm,grade,purchasePrice,currentValue,purchaseDate,purchaseLocation,isWishlist
2 Euro 2007 EU Presidency,Europe,Bimetallic,2 Euro,Portugal,modern,Lisbon,8.5,25.75,UNC,3,4,2024-03-15,Coin shop,false
1 Escudo 1986,,Nickel brass,1 Escudo,Portugal,modern,Lisbon,1.7,16,VF,0.5,1,2025-01-20,Local show,false</pre>

        <h4>Where Things Live in Settings</h4>
        <table>
          <thead>
            <tr><th>Tab</th><th>What is there</th></tr>
          </thead>
          <tbody>
            <tr><td><strong>Account</strong></td><td>Profile and password</td></tr>
            <tr><td><strong>Appearance</strong></td><td>Theme, language, and display preferences</td></tr>
            <tr><td><strong>Data</strong></td><td>Custom mint locations</td></tr>
            <tr><td><strong>Tools</strong></td><td>Image processor settings</td></tr>
            <tr><td><strong>Conversations</strong></td><td>Saved agent chats</td></tr>
            <tr><td><strong>Backups</strong></td><td>Collection import, ZIP export, PDF catalog export, CSV template</td></tr>
            <tr><td><strong>Help</strong></td><td>This guide</td></tr>
          </tbody>
        </table>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Using Orla Numis Features</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>Orla Numis supports collection cataloging, acquisition planning, social sharing, and AI-assisted research. These workflows are optional; start with collection import or Quick Capture, then enable integrations as needed.</p>

        <h4>Fast Intake</h4>
        <ul>
          <li><strong>Where to start</strong> — Both intake flows live under <strong>Identify Coin</strong> in the menu; the drafts list is the <strong>All drafts</strong> action on that page.</li>
          <li><strong>Coin Lookup</strong> — Photograph a coin or a certified (NGC) slab, review extracted details, and save the result to your collection or wish list. <strong>Identify Coin → Analysis History</strong> keeps past deep identification jobs, including their artifacts and provider runs.</li>
          <li><strong>Voice notes</strong> — On supported browsers, use <strong>Dictate notes</strong> in Quick Identify or saved-coin Deep Analysis, review the English transcript, then submit with the existing action. Your browser or device provider may process the audio; Orla Numis does not store it. Typing remains available.</li>
          <li><strong>Quick Capture</strong> — Save show-floor photos and notes as drafts, resume them later, and promote a completed draft into either your collection or wish list. Drafts stay out of collection, wish list, stats, and health totals until promotion.</li>
        </ul>

        <h4>Sharing and Discovery</h4>
        <ul>
          <li><strong>Wishlist search alerts</strong> — Save search criteria, run alerts on a schedule or manually, review candidates, dismiss poor matches, and convert accepted candidates into wish list items.</li>
          <li><strong>Collection health</strong> — Use Stats health views to track the score, missing images, metadata gaps, AI coverage gaps, and suggested improvements. It also asks for the theme and the mint on the map, last and without changing the score; at the end of the page, <strong>Complete data</strong> proposes what many pieces lack at once, with a tab for the themes (from the name) and one for the monetary systems (from the Numista type the piece is linked to, no requests used, or from the country and year). Choosing "No theme" or "Monetary system missing" takes you there. Numista's systems are always named in Portuguese.</li>
          <li><strong>Mint Map</strong> — Use Stats → Map to see mint locations and geographic distribution for coins with mapped mint data.</li>
        </ul>

        <h4 data-testid="help-coin-copilot">Coin Copilot (Beta)</h4>
        <ul>
          <li><strong>What it is</strong> — When your administrator turns on Coin Copilot, the same chat drawer plans several steps, calls read-only helpers (collection, dealer, auction and price-trend searches), and then answers. It never changes your coins, wishlist or purchases.</li>
          <li><strong>How to tell</strong> — The chat shows a <strong>Beta · Coin Copilot</strong> label, a step checklist while it works, and a Source evidence card for each search. Without that label you are using the original Coin Agent described below.</li>
          <li><strong>Questions and results</strong> — It may pause to ask a clarifying question when a request is ambiguous. Market searches return 5 listings by default; ask for more to get up to 10.</li>
          <li><strong>Limits</strong> — Coin show search is not available in Copilot yet. Deep Analysis from the chat only works when your administrator allows it.</li>
          <li><strong>Learn more</strong> — See the collector's guide <em>How Coin Copilot Works</em> in the project documentation.</li>
        </ul>

        <h4>Coin Agent</h4>
        <ul>
          <li><strong>Coin Agent</strong> — When Coin Copilot is off, open the chat from <strong>Agent</strong> in the menu (or the draggable launcher in PWA mode) to search listings, find shows, ask portfolio questions, or ask collection cleanup questions such as which coins have no theme or no mint on the map.</li>
          <li><strong>Starter prompts</strong> — The drawer includes acquisition examples plus a collection cleanup starter for coins without a theme.</li>
        </ul>

        <h4>Sets</h4>
        <ul>
          <li><strong>Set types</strong> — Make a set from the commemorative catalogue or a challenge (a list of the coins to find), from filters (matching coins join by themselves), by choosing the coins one by one, or as a goal where wishlist items are what is still missing.</li>
          <li><strong>Completion</strong> — Catalogue, challenge and goal sets show how far along you are.</li>
        </ul>

        <h4>Stats Views</h4>
        <ul>
          <li><strong>Summary</strong> — Collection totals, rankings, distribution charts, and portfolio overview.</li>
          <li><strong>Timeline and Map</strong> — Chronological collection history plus mint geography for mapped coins.</li>
          <li><strong>Health</strong> — Scorecards for missing images, metadata gaps, AI analysis gaps, stale valuations, and cleanup suggestions.</li>
        </ul>

        <h4>AI Assistants</h4>
        <ul>
          <li><strong>Coin analysis</strong> — Run vision-model analysis on a coin's obverse/reverse photos from its detail page for attribution and description help.</li>
          <li><strong>Deep identification</strong> — Longer-running multi-provider identification, with each job's artifacts and provider runs kept under <strong>Identify Coin → Analysis History</strong>.</li>
          <li><strong>Grading assistant</strong> — Estimate a grade from photos. Treat it as a second opinion, not a substitute for a third-party grade.</li>
          <li><strong>Price trends</strong> — Market trend analysis for a coin or type.</li>
          <li><strong>Gap analysis</strong> — Suggestions for what is missing from the collection, based on what you already own.</li>
          <li><strong>Photography guide</strong> — Feedback on image quality so a re-shoot fixes the right thing.</li>
          <li><strong>Similar lots</strong> — Find auction listings matching a coin or wish list entry.</li>
        </ul>

        <h4>Organizing</h4>
        <ul>
          <li><strong>Bulk operations</strong> — Enter select mode from the collection toolbar to add several coins (or banknotes) to a set, give them one grade, theme, rarity or presentation (coins only), put them on the trade list, or delete them, at once instead of opening each one. When the search has more than one page, <strong>Select all N coins</strong> picks every one it finds, not only the page's. Another search or filter unselects them (another page does not), and changing 20 or more at once asks first. After each change, the toast offers <strong>Undo</strong> for 10 seconds, to put back what each one had (deleting is not undone).</li>
          <li><strong>Trade list</strong> — Coins and banknotes with a quantity above 1 appear in the <strong>Trade list</strong> in the menu, ready to share with other collectors. To trade one you have only once, select it in the gallery and choose <strong>Trade list</strong>: it stays there with all its copies until you take the mark away. In the gallery those items show the trade icon, and the <strong>Only on the trade list</strong> filter shows every one on the list; <strong>See in the gallery</strong>, on the list itself, opens it that way.</li>
        </ul>

        <h4>Backups and Export</h4>
        <ul>
          <li><strong>Export ZIP</strong> — <strong>Settings → Backups</strong> exports the full collection, images included, as a restorable archive.</li>
          <li><strong>Export PDF</strong> — Generate an insurance and provenance catalog with photos and structured data from the same tab.</li>
          <li><strong>Import</strong> — The same tab imports a JSON backup, a CSV or a collection exported from uCoin, and offers the CSV template described in the Getting Started section above.</li>
          <li><strong>Saved conversations</strong> — <strong>Settings → Conversations</strong> keeps past agent chats so you can reopen or delete them.</li>
        </ul>

        <h4>Capture, Images, and Offline Use</h4>
        <ul>
          <li><strong>Camera capture</strong> — Quick Capture, Coin Lookup, and image upload flows start the camera only after you tap a camera action.</li>
          <li><strong>Image tools</strong> — Attach uploaded or pasted image URLs, use responsive image variants, remove backgrounds, clip coins, and extract text from store cards or certificates.</li>
          <li><strong>PWA/offline</strong> — Install Orla Numis as a PWA for mobile-style navigation, offline read access, cached collection browsing, and a draggable agent launcher in PWA mode.</li>
        </ul>

        <h4>Alerts</h4>
        <ul>
          <li><strong>Alert review</strong> — Wishlist search alerts create candidate runs for review.</li>
        </ul>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">What to collect</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>Orla Numis is made for modern coins and banknotes: the euro, the escudo and the réis, world coins and banknotes. Here are the main areas and what sets them apart.</p>
        <h4>Circulating euro coins</h4>
        <ul>
          <li><strong>Eight values</strong> — 1, 2 and 5 cents (copper-plated steel), 10, 20 and 50 cents (Nordic gold), 1 and 2 euros (bimetallic).</li>
          <li><strong>Two sides</strong> — the common side, the same in every country, and the national side, designed by each country. A coin circulates throughout the euro area, whatever its national side.</li>
          <li><strong>Who issues them</strong> — the euro area countries and, by agreement, Andorra, Monaco, San Marino and the Vatican, which strike few coins and are therefore the most sought after.</li>
        </ul>
        <h4>Commemorative 2 euro coins</h4>
        <p>Since 2004, countries may give the national side of the 2 euro coin a commemorative design. They are legal tender throughout the euro area, so they turn up in your change.</p>
        <ul>
          <li><strong>How many</strong> — each country may issue two a year, besides the joint issues of all the countries, such as those for 50 years of the Treaty of Rome (2007), ten years of the euro (2012) and 35 years of Erasmus (2022).</li>
          <li><strong>Versions</strong> — the same commemorative is released in rolls for circulation and, for collectors, in coin cards, BU or proof.</li>
          <li><strong>Theme</strong> — in Orla Numis, the <strong>Theme</strong> field (Sport, Fauna, People…) groups commemoratives by what they show, and the galleries filter by it. When you add an item with no theme, the app picks it from the name ("Jogos Olímpicos" gives Sport); you can change it afterwards.</li>
        </ul>
        <h4>Collector coins</h4>
        <p>Coins with face values of their own (in Portugal, for example, 5, 7.50 or 10 euros), many in silver or gold. They are legal tender only in the issuing country and sell above face value, from the mint or from coin shops.</p>
        <h4>Escudos and réis</h4>
        <ul>
          <li><strong>Réis</strong> — Portugal's money until the Republic; the sets include a challenge with the réis types from 1835 to 1910.</li>
          <li><strong>Escudo</strong> — from 1911 until the euro, at 1,000 réis to the escudo; at the change to the euro, 200.482 escudos were worth one euro. Many collectors gather the coins of each period of the Republic.</li>
          <li><strong>Periods</strong> — with Portugal chosen, the gallery's <strong>Period</strong> filter divides the coins as uCoin does: European Union (Euro), Portuguese Republic 1986–2001, 1969–1986 and 1910–1969, and the Kingdom's periods.</li>
        </ul>
        <h4>Banknotes</h4>
        <ul>
          <li><strong>A gallery of their own</strong> — banknotes have their own gallery, with the series, serial number, signatures, printer and size.</li>
          <li><strong>Replacement notes</strong> — printed to replace notes that came out faulty; they are scarcer, and the serial number tells them apart.</li>
          <li><strong>Specimens</strong> — notes overprinted "SPECIMEN", made for banks and archives; they have no face value.</li>
          <li><strong>Souvenir notes</strong> — such as 0 euro notes: they look like banknotes but are not money. Orla Numis keeps them as souvenirs.</li>
        </ul>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-gold bg-gold-glow px-[0.85rem] py-[0.6rem] text-body"><strong>Where to start:</strong> commemorative 2 euro coins from your change. They cost their face value, each has a story, and the Orla Numis catalogue shows the ones you are missing.</p>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Condition and grade</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>The grade describes how worn a coin is and weighs heavily on its value. Listings and Numista use the international abbreviations:</p>
        <table>
          <thead>
            <tr><th>Grade</th><th>Abbreviation</th><th>Description</th></tr>
          </thead>
          <tbody>
            <tr><td>Good</td><td>G</td><td>Heavily worn; the design shows in outline, the legend in part.</td></tr>
            <tr><td>Very Good</td><td>VG</td><td>Strong wear, but the main features stand out.</td></tr>
            <tr><td>Fine</td><td>F</td><td>Moderate wear; most of the design and legend readable.</td></tr>
            <tr><td>Very Fine</td><td>VF</td><td>Light wear on the high points; details sharp.</td></tr>
            <tr><td>Extremely Fine</td><td>XF / EF</td><td>Minimal wear, only on the highest points.</td></tr>
            <tr><td>About Uncirculated</td><td>AU</td><td>Only traces of circulation; nearly all the original lustre.</td></tr>
            <tr><td>Uncirculated</td><td>UNC</td><td>Never circulated: no wear, though it may have bag marks.</td></tr>
          </tbody>
        </table>
        <h4>Terms used in Portugal</h4>
        <p>Portuguese dealers and auction houses also use their own terms, roughly: <strong>REG</strong> (regular) ≈ G, <strong>BC</strong> (bem conservada) ≈ F, <strong>MBC</strong> (muito bem conservada) ≈ VF, <strong>Bela</strong> ≈ XF, <strong>Soberba</strong> ≈ UNC, and <strong>FDC</strong> (flor de cunho) for a perfect coin.</p>
        <h4>Finishes</h4>
        <table>
          <thead>
            <tr><th>Finish</th><th>What it is</th></tr>
          </thead>
          <tbody>
            <tr><td>Circulation</td><td>Struck for everyday use; from a bank roll it may be UNC.</td></tr>
            <tr><td>BU / BNC</td><td>"Brilliant uncirculated": a more careful strike, sold in a folder or coin card.</td></tr>
            <tr><td>Proof</td><td>Polished dies: mirror fields and frosted relief; sold in a case.</td></tr>
          </tbody>
        </table>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-gold bg-gold-glow px-[0.85rem] py-[0.6rem] text-body"><strong>In Orla Numis</strong>, the grade decides which Numista price gives the coin its value (G, VG, F, VF, XF, AU or UNC). You may write it in Portuguese (MBC, Bela…); coins without a grade, or in proof, get no such price.</p>
        <h4>Certification</h4>
        <p>NGC and PCGS (coins) and PMG (banknotes) authenticate and grade on a 1 to 70 scale, and seal the piece in a holder with a certificate number. It pays off for expensive pieces; for common commemoratives, it costs more than it adds.</p>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Reference catalogues</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>A catalogue gives each type of coin or banknote a number, so everyone means the same piece. The most used for modern coins and banknotes:</p>
        <table>
          <thead>
            <tr><th>Catalogue</th><th>Name</th><th>Scope</th></tr>
          </thead>
          <tbody>
            <tr><td><strong>Numista</strong></td><td>Numista (N#)</td><td>Free, collaborative catalogue of the world's coins and banknotes, with photos, mintages and prices. Built into Orla Numis.</td></tr>
            <tr><td><strong>KM</strong></td><td>Standard Catalog of World Coins</td><td>The Krause-Mishler catalogue of world coins; the number most quoted in listings.</td></tr>
            <tr><td><strong>Y</strong></td><td>Yeoman</td><td>R. S. Yeoman's numbers, still used for some countries and periods.</td></tr>
            <tr><td><strong>Pick</strong></td><td>Standard Catalog of World Paper Money</td><td>The reference for world banknotes, begun by Albert Pick.</td></tr>
            <tr><td><strong>Gomes</strong></td><td>Moedas Portuguesas</td><td>Alberto Gomes's catalogue of Portuguese coins, the most used in Portugal.</td></tr>
          </tbody>
        </table>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-gold bg-gold-glow px-[0.85rem] py-[0.6rem] text-body"><strong>To start</strong> you need no books: <a href="https://en.numista.com" target="_blank" rel="noopener">Numista</a> and <a href="https://en.ucoin.net" target="_blank" rel="noopener">uCoin</a> are free and give the KM and Pick numbers too.</p>
        <h4>How to read a reference</h4>
        <ul>
          <li><strong>KM# 631</strong> — that country's type 631 in the Krause-Mishler catalogue.</li>
          <li><strong>N# 1234</strong> — Numista type 1234; the type's page has the number in its address.</li>
          <li><strong>Pick 180</strong> — note 180 in the Pick listing of that country (the numbering starts again for each country).</li>
        </ul>
        <p>On the coin's page, the <strong>Catalog References</strong> section keeps the catalogue and the number. The legacy <code>referenceUrl</code>/<code>referenceText</code> fields still hold a link to a listing.</p>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Reading a coin and a banknote</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <p>Knowing where to look helps you identify a piece and spot the variants worth more.</p>
        <h4>Euro coins</h4>
        <table>
          <thead>
            <tr><th>Feature</th><th>What it tells you</th></tr>
          </thead>
          <tbody>
            <tr><td>National side</td><td>The issuing country; the common side only gives the value.</td></tr>
            <tr><td>Year</td><td>The year of striking, which may differ from the year commemorated.</td></tr>
            <tr><td>Mint mark</td><td>Some countries strike in several mints: German coins carry A, D, F, G or J; Greek coins of 2002 marked S, F or E were struck in Finland, France and Spain.</td></tr>
            <tr><td>Edge</td><td>On the 2 euro coin, the edge lettering changes from country to country.</td></tr>
          </tbody>
        </table>
        <h4>Euro banknotes</h4>
        <table>
          <thead>
            <tr><th>Feature</th><th>What it tells you</th></tr>
          </thead>
          <tbody>
            <tr><td>Series</td><td>The first series (2002) or the "Europa" series (since 2013), with Europa's portrait in the watermark.</td></tr>
            <tr><td>Signature</td><td>The ECB president: Duisenberg, Trichet, Draghi or Lagarde.</td></tr>
            <tr><td>Serial number</td><td>In the first series, the first letter gives the country (M is Portugal); in the "Europa" series, the printing works.</td></tr>
          </tbody>
        </table>
        <h4>Banco de Portugal banknotes</h4>
        <ul>
          <li><strong>Chapa</strong> — each banknote design has a plate number ("Chapa 13"), which Orla Numis keeps in <strong>Series or issue</strong>.</li>
          <li><strong>Issue date</strong> — the same plate was issued on several dates, and some are much scarcer.</li>
          <li><strong>Signatures</strong> — those of the governor and directors change with the dates and tell the variants apart.</li>
        </ul>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-gold bg-gold-glow px-[0.85rem] py-[0.6rem] text-body"><strong>Tip:</strong> on a banknote linked to Numista, choose the issue by its date and signatures; the signatures, the Pick number and the printed date are filled in.</p>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Buying and swapping</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <h4>Where to find them</h4>
        <ul>
          <li><strong>In your change and in rolls</strong> — commemorative 2 euro coins and everyday coins, at face value.</li>
          <li><strong>Mints</strong> — INCM (the Portuguese mint), Monnaie de Paris, Münze Österreich and others sell their collector coins, coin cards and sets.</li>
          <li><strong>Coin shops and fairs</strong> — to see the pieces in hand and talk to people who know them.</li>
          <li><strong>Auctions and online marketplaces</strong> — more choice and more risk; prefer sellers with good feedback and returns.</li>
          <li><strong>Swaps</strong> — Numista and uCoin have swap lists between collectors; in Orla Numis, coins and banknotes with a quantity above 1 make up your list of duplicates to trade.</li>
        </ul>
        <h4>What to check before buying</h4>
        <ul>
          <li><strong>A photo of the piece itself</strong> — not a catalogue image.</li>
          <li><strong>The grade</strong> — compare with Numista's photos for the same grade.</li>
          <li><strong>The packaging</strong> — a coin taken out of its card or case is worth less than one still in it.</li>
          <li><strong>The reference price</strong> — Numista's prices and recent sales, not asking prices.</li>
          <li><strong>The mintage</strong> — a small mintage explains a high price; a common one does not.</li>
        </ul>
        <h4>What it may be worth</h4>
        <table>
          <thead>
            <tr><th>Piece</th><th>What to expect</th></tr>
          </thead>
          <tbody>
            <tr><td>Common commemorative, from change</td><td>Face value; a little more in UNC.</td></tr>
            <tr><td>Coin card or BU</td><td>A few times face value, depending on the mintage.</td></tr>
            <tr><td>Proof in its case</td><td>More, especially silver ones with small mintages.</td></tr>
            <tr><td>Microstates</td><td>Monaco, the Vatican, San Marino and Andorra are nearly always worth more than face; Monaco's 2007 2 euro coin (Grace Kelly) is among the dearest.</td></tr>
            <tr><td>Mint errors</td><td>Only genuine ones, once confirmed; most "error coins" for sale only have wear or damage.</td></tr>
          </tbody>
        </table>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Things to watch out for</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <h4>Fakes and scams</h4>
        <ul>
          <li><strong>"This 2 euro coin is worth thousands"</strong> — listings and news like that are nearly always about common coins worth their face value. Check on Numista.</li>
          <li><strong>"Gold" or coloured coins</strong> — common coins painted or plated after striking, sold as rare. They have no numismatic value.</li>
          <li><strong>Fake 2 euro coins</strong> — they circulate. Check the weight (8.5 g) and diameter (25.75 mm), the sharpness of the design and the join between the ring and the centre.</li>
          <li><strong>Fake banknotes</strong> — follow the ECB's advice: feel, look, tilt. Feel the raised print, look at the watermark and security thread against the light, and tilt for the hologram and the colour-changing number.</li>
          <li><strong>Overgrading</strong> — "UNC" on a worn coin is common. Learn to grade from reference photos.</li>
          <li><strong>Fake holders</strong> — there are counterfeit NGC, PCGS and PMG holders too: check the certificate number on the service's website.</li>
        </ul>
        <h4>Looking after the collection</h4>
        <p class="my-3 rounded-r-sm border-l-[3px] border-l-warning bg-status-error-tint px-[0.85rem] py-[0.6rem] text-body text-text-primary">🚫 <strong>Never clean a coin.</strong> Brushing, polishing or cleaning products leave scratches and strip the original lustre, and a cleaned coin is worth much less.</p>
        <ul>
          <li><strong>Hold it by the edge</strong> — preferably with cotton or nitrile gloves; fingers leave marks that turn into stains.</li>
          <li><strong>No PVC</strong> — soft PVC flips and pages release chemicals that stain coins. Use capsules, cardboard 2x2 holders or PVC-free albums.</li>
          <li><strong>Banknotes</strong> — keep them flat, in polyester sleeves, without folding, clips or tape.</li>
          <li><strong>Place</strong> — cool, dry and dark; humidity and temperature swings damage metal and paper.</li>
          <li><strong>Coin cards and cases</strong> — do not open them: the coin is worth more in its original packaging.</li>
        </ul>
        <h4>Red flags at a glance</h4>
        <table>
          <thead>
            <tr><th>🚩 Red flag</th><th>What it means</th></tr>
          </thead>
          <tbody>
            <tr><td>Price far above Numista's for a common coin</td><td>A scam or a mistake: common coins are worth face value</td></tr>
            <tr><td>Price far below for a rare one</td><td>Probably fake</td></tr>
            <tr><td>Wrong weight or diameter</td><td>A counterfeit</td></tr>
            <tr><td>Unnatural colour or shine</td><td>A painted, plated or cleaned coin</td></tr>
            <tr><td>A catalogue photo instead of the piece</td><td>You do not know what you will get</td></tr>
            <tr><td>No returns</td><td>The seller does not trust what they sell</td></tr>
          </tbody>
        </table>
      </div>
    </details>

    <details class="group mb-2 overflow-hidden rounded-sm border border-border-subtle open:border-gold-dim">
      <summary class="flex cursor-pointer list-none items-center gap-2 bg-surface px-4 py-3 text-base font-semibold text-text-primary transition-colors before:text-chip before:text-text-muted before:content-['▸'] before:transition-transform hover:bg-card-hover group-open:before:rotate-90 [&::-webkit-details-marker]:hidden">Useful resources</summary>
      <div class="data-table overflow-x-auto px-4 py-4 text-base leading-[1.65] text-text-secondary [&_a:hover]:underline [&_code]:text-text-primary [&_h4:first-child]:mt-0 [&_h4]:mt-5 [&_h4]:mb-2 [&_h4]:text-base [&_h4]:text-text-primary [&_li]:mb-[0.35rem] [&_ol]:mb-3 [&_ol]:ml-5 [&_ol]:list-decimal [&_p]:mb-3 [&_pre]:my-3 [&_pre]:overflow-x-auto [&_pre]:whitespace-pre [&_pre]:rounded-sm [&_pre]:border [&_pre]:border-border-subtle [&_pre]:bg-input [&_pre]:p-3 [&_pre]:text-chip [&_pre]:text-text-primary [&_table]:my-3 [&_table]:table-fixed [&_table]:text-body [&_td]:px-[0.65rem] [&_td]:py-2 [&_td]:break-words [&_th]:px-[0.65rem] [&_th]:py-2 [&_ul]:mb-3 [&_ul]:ml-5 [&_ul]:list-disc">
        <h4>Catalogues and official sites</h4>
        <ul>
          <li><a href="https://en.numista.com" target="_blank" rel="noopener"><strong>Numista</strong></a> — catalogue of the world's coins and banknotes, with prices and swaps (built into this app)</li>
          <li><a href="https://en.ucoin.net" target="_blank" rel="noopener"><strong>uCoin</strong></a> — catalogue and collection manager; Orla Numis imports uCoin collections</li>
          <li><a href="https://www.ecb.europa.eu" target="_blank" rel="noopener"><strong>European Central Bank</strong></a> — each year's commemorative coins and the banknotes' security features</li>
          <li><a href="https://www.bportugal.pt" target="_blank" rel="noopener"><strong>Banco de Portugal</strong></a> — Portuguese banknotes and coins, from the escudo to the euro</li>
          <li><a href="https://www.incm.pt" target="_blank" rel="noopener"><strong>INCM</strong></a> — Portuguese collector coins and their release plan</li>
        </ul>
        <h4>Communities</h4>
        <ul>
          <li><a href="https://en.numista.com/forum/" target="_blank" rel="noopener"><strong>Numista forum</strong></a> — identification, swaps and news, with sections by country</li>
          <li><a href="https://www.reddit.com/r/coins/" target="_blank" rel="noopener"><strong>r/coins</strong></a> — Reddit community for identification and discussion</li>
          <li><a href="https://www.reddit.com/r/banknotes/" target="_blank" rel="noopener"><strong>r/banknotes</strong></a> — the same, for banknotes</li>
        </ul>
        <h4>Books</h4>
        <ul>
          <li><em>Standard Catalog of World Coins</em> (Krause) — the KM numbers, in volumes by century</li>
          <li><em>Standard Catalog of World Paper Money</em> (Pick) — the world's banknotes</li>
          <li><em>Moedas Portuguesas e do Território Português antes da Fundação da Nacionalidade</em>, by Alberto Gomes — Portuguese coins and their values</li>
        </ul>
      </div>
    </details>
  </section>
</template>
