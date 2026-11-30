export default {
  share: 'Share List',
  addTo: 'Add to wishlist',
  tabs: {
    label: 'Coins or banknotes',
    coins: { one: 'Coins ({count})', other: 'Coins ({count})' },
    banknotes: { one: 'Banknotes ({count})', other: 'Banknotes ({count})' },
  },
  empty: {
    banknotesTitle: 'No banknote on the wishlist yet',
    banknotesBody: 'In the banknote catalogue search (Add banknote › Catalogue), the heart saves a banknote here.',
    title: 'Your wishlist is empty',
    body: 'Add coins to your wishlist to track what you\'re looking for',
    searchAi: 'Search for Coins with AI',
  },
  add: {
    fromUrl: 'Add from URL',
    fromUrlHint: 'Import and review a public dealer listing.',
    fromImage: 'Add from image analysis',
    fromImageHint: 'Photograph or upload a coin for identification.',
    another: 'Add another way',
  },
  leave: {
    title: 'On your wishlist',
    message: {
      one: 'This coin was on your wishlist: {names}. Take it off the wishlist now that you have it?',
      other: 'These {count} wishlist coins are this one: {names}. Take them off the wishlist now that you have it?',
    },
    confirm: { one: 'Take it off', other: 'Take them off' },
    keep: 'Keep on the wishlist',
    done: { one: 'Taken off the wishlist.', other: '{count} coins taken off the wishlist.' },
    failed: 'The coin could not be taken off the wishlist. Delete it from its page on the wishlist.',
  },
  filters: {
    country: 'Country',
    allCountries: 'All countries',
    year: 'Year',
    allYears: 'All years',
    noMatch: 'No coin of the wishlist matches these filters',
  },
  card: {
    markPurchased: 'Mark as bought',
    remove: 'Remove from the wishlist',
    about: '~ {price}',
    faceValue: 'About its face value ({denomination}): no price saved',
    confirmRemove: 'Remove «{name}» from the wishlist? This cannot be undone.',
    confirmRemoveButton: 'Remove',
    removeFailed: 'Could not remove it from the wishlist. Try again in a moment.',
  },
  trades: {
    title: 'Trade list',
  },
}
