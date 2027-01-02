// The words of the page. A viewer adds its own.
const words = {
  en: {
    close: "Close", minimize: "Minimize", versions: "Versions", save: "Save as file", controls: "Controls", Picture: "Picture", Video: "Video", rendering: "{what} {far}", stopRender: "Stop", openRender: "Open render", older: "Older", newer: "Newer", hints: "{n} hints", "one hint": "1 hint", reset: "Back to defaults",
    rename: "Rename", emptyTitle: "Something is being made here", emptyText: "It appears as soon as there is something to see.", making: "Still being made", nothingTitle: "There is nothing here yet", nothingText: "The work ended before there was something to keep. Ask for it again in the chat.",
    byAgent: "Agent", byUser: "You", broken: "does not build", newest: "Newest", restore: "Restore", back: "Back to newest",
    viewing: "Version {n}", adjusted: "Adjusted by hand", behind: "The newest change does not work yet", whole: "Everything", onePart: "One part", restored: "Version {n} is back",
    gone: "Open this canvas again from the app.", offline: "No connection. Trying again …", failed: "That did not work.",
    openInBrowser: "Open in the browser", ask: "Mention in chat", mentioned: "Added to your message",
  },
  de: {
    close: "Schließen", minimize: "Minimieren", versions: "Versionen", save: "Als Datei sichern", controls: "Regler", Picture: "Bild", Video: "Video", rendering: "{what} {far}", stopRender: "Stoppen", openRender: "Render öffnen", older: "Älter", newer: "Neuer", hints: "{n} Hinweise", "one hint": "1 Hinweis", reset: "Auf Standard zurück",
    rename: "Umbenennen", emptyTitle: "Hier entsteht gerade etwas", emptyText: "Es erscheint, sobald es etwas zu sehen gibt.", making: "Entsteht noch", nothingTitle: "Hier ist noch nichts", nothingText: "Die Arbeit endete, bevor es etwas zu behalten gab. Frag im Chat noch einmal danach.",
    byAgent: "Agent", byUser: "Du", broken: "lässt sich nicht bauen", newest: "Neueste", restore: "Wiederherstellen", back: "Zur neuesten",
    viewing: "Version {n}", adjusted: "Von Hand angepasst", behind: "Die neueste Änderung funktioniert noch nicht", whole: "Alles", onePart: "Ein Teil", restored: "Version {n} ist wieder da",
    gone: "Öffne diese Fläche in der App noch einmal.", offline: "Keine Verbindung. Neuer Versuch …", failed: "Das hat nicht geklappt.",
    openInBrowser: "Im Browser öffnen", ask: "Im Chat erwähnen", mentioned: "Steht jetzt in deiner Nachricht",
  },
};

const asked = new URLSearchParams(location.search).get("lang") ?? navigator.language;
export const language = asked.toLowerCase().startsWith("de") ? "de" : "en";

export function addWords(more) {
  Object.assign(words.en, more.en);
  Object.assign(words.de, more.de);
}

// t is a text in the user's language, with {name} filled in.
export function t(key, values = {}) {
  const text = words[language][key] ?? words.en[key] ?? key;
  return text.replace(/\{(\w+)\}/g, (_, name) => values[name] ?? "");
}

export function when(date) {
  return new Intl.DateTimeFormat(language, { dateStyle: "short", timeStyle: "short" }).format(new Date(date));
}
