const store = new Map<string, string>()

Object.defineProperty(globalThis, "localStorage", {
  value: {
    getItem: (key: string) => store.get(key) ?? null,
    setItem: (key: string, value: string) => void store.set(key, value),
    removeItem: (key: string) => void store.delete(key),
    clear: () => store.clear(),
  },
  configurable: true,
})

Object.defineProperty(globalThis, "navigator", {
  value: { language: "en-US" },
  configurable: true,
})

Object.defineProperty(globalThis, "document", {
  value: { documentElement: { lang: "en" } },
  configurable: true,
})
