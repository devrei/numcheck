// Part of step 1: the currencies a number may carry, before or after it. Port of currency.go.
//
// Each way of writing a currency maps to the unit numcheck records, usually its symbol: "USD",
// "US$" and "dollars" are all "$". Two amounts are compared only when their units are the same
// (pence and pounds aside, convert.ts): there are no exchange rates. Where one symbol serves
// several currencies ("kr" for Swedish, Norwegian and Danish kroner), the unit is that symbol.
//
// Matching is case-sensitive, because "20 ft" is twenty feet, not twenty forints ("20 Ft").

import { endsLatin, quoteMeta } from "./text.ts"

/** ISO 4217 codes, written before or after a number, and the unit each means. source.ts also reads
 * them from JSON key names: "price_eur", "cost_krw". */
export const currencyCodes: Record<string, string> = {
  GBP: "£", USD: "$", EUR: "€", PHP: "₱", KRW: "₩", JPY: "¥", CNY: "CN¥", INR: "₹",
  BRL: "R$", RUB: "₽", UAH: "₴", TRY: "₺", VND: "₫", THB: "฿", ILS: "₪", NGN: "₦",
  PKR: "₨", BDT: "৳", KZT: "₸", PLN: "zł", CZK: "Kč", HUF: "Ft", RON: "lei", BGN: "лв",
  IDR: "Rp", MYR: "RM", CHF: "CHF", AUD: "A$", CAD: "C$", HKD: "HK$", SGD: "S$",
  NZD: "NZ$", MXN: "MX$", TWD: "NT$", SEK: "kr", NOK: "kr", DKK: "kr",
  SAR: "SAR", AED: "AED", EGP: "EGP", ZAR: "ZAR", KES: "KSh", GEL: "₾", AZN: "₼",
}

/** Symbols written before or after a number. */
const currencySymbols: Record<string, string> = {
  "£": "£", $: "$", "€": "€", "₱": "₱", "₩": "₩", "¥": "¥", "₹": "₹", "₽": "₽", "₴": "₴", "₺": "₺",
  "₫": "₫", "฿": "฿", "₪": "₪", "₦": "₦", "₨": "₨", "৳": "৳", "₸": "₸", "₾": "₾", "₼": "₼", "₡": "₡",
  "₲": "₲", "₵": "₵", "₭": "₭", "₮": "₮",
  R$: "R$", US$: "$", A$: "A$", C$: "C$", HK$: "HK$", S$: "S$", NZ$: "NZ$", NT$: "NT$",
  Rp: "Rp", RM: "RM", KSh: "KSh",
}

/** Words written only after a number. */
const currencyWordsAfter: Record<string, string> = {
  zł: "zł", Kč: "Kč", kr: "kr", "kr.": "kr", Ft: "Ft", lei: "lei", лв: "лв", "лв.": "лв",
  "руб.": "₽", руб: "₽", рублей: "₽", рубля: "₽", рубль: "₽", грн: "₴", "грн.": "₴",
  đồng: "₫", đ: "₫", บาท: "฿", টাকা: "৳", 원: "₩", 円: "¥", 元: "CN¥",
  euro: "€", euros: "€", Euro: "€", dollars: "$", rupees: "₹", lira: "₺",
}

/** What may be written before or after a number, and its unit. */
export const currencyBefore: Record<string, string> = { ...currencyCodes, ...currencySymbols }
export const currencyAfter: Record<string, string> = { ...currencyBefore, ...currencyWordsAfter }

/** A regular expression matching any of words exactly (case kept), longest first. With wordEnd, a
 * word ending in a Latin letter must end there ("kr" is not the start of "kraft"); without it,
 * digits may follow at once, as they do after a prefix ("Rp15.000"). */
function exactAlternation(words: Record<string, string>, wordEnd: boolean): string {
  const ws = Object.keys(words).sort((a, b) => b.length - a.length || (a < b ? -1 : a > b ? 1 : 0))
  return "(?:" + ws.map((w) => quoteMeta(w) + (wordEnd && endsLatin(w) ? "\\b" : "")).join("|") + ")"
}

export const currencyBeforePattern = exactAlternation(currencyBefore, false)
export const currencyAfterPattern = exactAlternation(currencyAfter, true)
