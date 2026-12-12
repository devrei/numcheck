package numcheck

import (
	"regexp"
	"sort"
	"strings"
)

// Part of step 1: the currencies a number may carry, before or after it.
//
// Each way of writing a currency maps to the unit numcheck records, usually its symbol: "USD",
// "US$" and "dollars" are all "$". Two amounts are compared only when their units are the same
// (pence and pounds aside, convert.go): there are no exchange rates. Where one symbol serves
// several currencies ("kr" for Swedish, Norwegian and Danish kroner), the unit is that symbol.
//
// Matching is case-sensitive, because "20 ft" is twenty feet, not twenty forints ("20 Ft").

// currencyCodes are ISO 4217 codes, written before or after a number, and the unit each means.
// source.go also reads them from JSON key names: "price_eur", "cost_krw".
var currencyCodes = map[string]string{
	"GBP": "£", "USD": "$", "EUR": "€", "PHP": "₱", "KRW": "₩", "JPY": "¥", "CNY": "CN¥", "INR": "₹",
	"BRL": "R$", "RUB": "₽", "UAH": "₴", "TRY": "₺", "VND": "₫", "THB": "฿", "ILS": "₪", "NGN": "₦",
	"PKR": "₨", "BDT": "৳", "KZT": "₸", "PLN": "zł", "CZK": "Kč", "HUF": "Ft", "RON": "lei", "BGN": "лв",
	"IDR": "Rp", "MYR": "RM", "CHF": "CHF", "AUD": "A$", "CAD": "C$", "HKD": "HK$", "SGD": "S$",
	"NZD": "NZ$", "MXN": "MX$", "TWD": "NT$", "SEK": "kr", "NOK": "kr", "DKK": "kr",
	"SAR": "SAR", "AED": "AED", "EGP": "EGP", "ZAR": "ZAR", "KES": "KSh", "GEL": "₾", "AZN": "₼",
}

// currencySymbols are written before or after a number.
var currencySymbols = map[string]string{
	"£": "£", "$": "$", "€": "€", "₱": "₱", "₩": "₩", "¥": "¥", "₹": "₹", "₽": "₽", "₴": "₴", "₺": "₺",
	"₫": "₫", "฿": "฿", "₪": "₪", "₦": "₦", "₨": "₨", "৳": "৳", "₸": "₸", "₾": "₾", "₼": "₼", "₡": "₡",
	"₲": "₲", "₵": "₵", "₭": "₭", "₮": "₮",
	"R$": "R$", "US$": "$", "A$": "A$", "C$": "C$", "HK$": "HK$", "S$": "S$", "NZ$": "NZ$", "NT$": "NT$",
	"Rp": "Rp", "RM": "RM", "KSh": "KSh",
}

// currencyWordsAfter are written only after a number.
var currencyWordsAfter = map[string]string{
	"zł": "zł", "Kč": "Kč", "kr": "kr", "kr.": "kr", "Ft": "Ft", "lei": "lei", "лв": "лв", "лв.": "лв",
	"руб.": "₽", "руб": "₽", "рублей": "₽", "рубля": "₽", "рубль": "₽", "грн": "₴", "грн.": "₴",
	"đồng": "₫", "đ": "₫", "บาท": "฿", "টাকা": "৳", "원": "₩", "円": "¥", "元": "CN¥",
	"euro": "€", "euros": "€", "Euro": "€", "dollars": "$", "rupees": "₹", "lira": "₺",
}

// currencyBefore and currencyAfter map what may be written before or after a number to its unit.
var currencyBefore, currencyAfter = func() (before, after map[string]string) {
	before, after = map[string]string{}, map[string]string{}
	for _, m := range []map[string]string{currencyCodes, currencySymbols} {
		for k, v := range m {
			before[k], after[k] = v, v
		}
	}
	for k, v := range currencyWordsAfter {
		after[k] = v
	}
	return before, after
}()

// exactAlternation is a regular expression matching any of words exactly (case kept), longest first.
// With wordEnd, a word ending in a Latin letter must end there ("kr" is not the start of "kraft");
// without it, digits may follow at once, as they do after a prefix ("Rp15.000").
func exactAlternation(words map[string]string, wordEnd bool) string {
	var ws []string
	for w := range words {
		ws = append(ws, w)
	}
	sort.Slice(ws, func(i, j int) bool { return len(ws[i]) > len(ws[j]) || (len(ws[i]) == len(ws[j]) && ws[i] < ws[j]) })
	for i, w := range ws {
		q := regexp.QuoteMeta(w)
		if last := w[len(w)-1]; wordEnd && last < 128 && (last|0x20 >= 'a' && last|0x20 <= 'z') {
			q += `\b`
		}
		ws[i] = q
	}
	return `(?:` + strings.Join(ws, "|") + `)`
}

var (
	currencyBeforePattern = exactAlternation(currencyBefore, false)
	currencyAfterPattern  = exactAlternation(currencyAfter, true)
)
