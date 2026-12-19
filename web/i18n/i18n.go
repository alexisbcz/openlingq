// Package i18n picks the interface language for each request and holds the
// messages the server writes itself, such as validation errors.
//
// Public pages (the landing page, pricing, the docs) have an address per
// language, /fr/pricing for French, so search engines index every language;
// Prefixed serves those. Elsewhere the language is a cookie (Cookie), set by
// the language switcher; a first visit gets the browser's Accept-Language,
// else English. The frontend's own messages live in
// resources/js/lib/i18n/dictionaries.
//
// To add a language: add it to Locales and dictionaries here, add
// messages_<code>.go, then mirror it in resources/js/lib/i18n/config.ts and
// add resources/js/lib/i18n/dictionaries/<code>.ts.
package i18n

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Locale string

const (
	English Locale = "en"
	French  Locale = "fr"
	Spanish Locale = "es"
)

// Locales lists the supported interface languages, English first.
var Locales = []Locale{English, French, Spanish}

const (
	Default = English
	// Cookie names the cookie that remembers the visitor's choice.
	Cookie = "locale"
)

var dictionaries = map[Locale]*Messages{English: &en, French: &fr, Spanish: &es}

// Parse returns the supported locale named by value.
func Parse(value string) (Locale, bool) {
	locale := Locale(value)

	return locale, slices.Contains(Locales, locale)
}

// Negotiate returns the best supported locale for an Accept-Language header,
// matching on the primary language ("fr-CA" counts as "fr").
func Negotiate(header string) Locale {
	best, bestQ := Default, 0.0
	for part := range strings.SplitSeq(header, ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		q := 1.0
		if value, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				continue
			}
			q = parsed
		}
		primary, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
		if locale, ok := Parse(primary); ok && q > bestQ {
			best, bestQ = locale, q
		}
	}

	return best
}

// FromRequest returns the language of the page's address for public pages
// under /fr or /es, else the visitor's choice, else their browser's.
func FromRequest(r *web.Request) Locale {
	if locale, ok := r.Value(prefixedKey{}).(Locale); ok {
		return locale
	}
	if c, err := r.Cookie(Cookie); err == nil {
		if locale, ok := Parse(c.Value); ok {
			return locale
		}
	}

	return Negotiate(r.Header.Get("Accept-Language"))
}

// For returns the server's messages in a locale, English for one it doesn't
// speak.
func For(locale Locale) *Messages {
	if messages, ok := dictionaries[locale]; ok {
		return messages
	}

	return dictionaries[Default]
}

// T returns the server's messages in the visitor's language.
func T(r *web.Request) *Messages {
	return dictionaries[FromRequest(r)]
}

// Prefix is the start of the public pages' addresses in a language: "" for
// English, "/fr" for French.
func Prefix(locale Locale) string {
	if locale == Default {
		return ""
	}

	return "/" + string(locale)
}

// PathPrefix is the language prefix of the current public page's address,
// or "" when it has none.
func PathPrefix(ctx context.Context) string {
	if locale, ok := ctx.Value(prefixedKey{}).(Locale); ok {
		return Prefix(locale)
	}

	return ""
}

type prefixedKey struct{}

// Prefixed serves a group of public pages in one language, whatever the
// cookie says. English pages have no prefix and follow the visitor.
type Prefixed struct{ Locale Locale }

func (p Prefixed) Handle(r *web.Request, next web.Next) *web.Response {
	r = r.WithContext(context.WithValue(r, prefixedKey{}, p.Locale))
	inertia.ViewData(r, "locale", string(p.Locale))

	return next(r)
}

// Middleware gives the root view the visitor's language, for <html lang>.
// Append it to the web group after inertia.Middleware.
type Middleware struct{}

func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	inertia.ViewData(r, "locale", string(FromRequest(r)))

	return next(r)
}
