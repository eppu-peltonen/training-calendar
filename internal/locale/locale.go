// Package locale writes numbers, durations and dates the way each of the app's interface
// languages does. It decides; it reads no clock, file or environment.
package locale

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Lang is an interface language.
type Lang int

const (
	English Lang = iota
	Finnish
)

// Langs are all the interface languages, in the order a choice of them lists them.
var Langs = []Lang{Finnish, English}

// codes are the languages' BCP 47 tags, as HTML's lang attribute and a stored setting write them.
var codes = map[Lang]string{English: "en", Finnish: "fi"}

// Code is the language's BCP 47 tag, such as "fi".
func (l Lang) Code() string { return codes[l] }

// ParseLang reads a language from its tag; ok is false for a language the app does not speak.
func ParseLang(code string) (l Lang, ok bool) {
	for l, c := range codes {
		if strings.EqualFold(c, code) {
			return l, true
		}
	}
	return English, false
}

// Preferred is the first language the app speaks in an Accept-Language header, which lists
// the browser's languages most wanted first, or English when it speaks none of them.
func Preferred(acceptLanguage string) Lang {
	for _, part := range strings.Split(acceptLanguage, ",") {
		tag, _, _ := strings.Cut(strings.TrimSpace(part), ";")
		primary, _, _ := strings.Cut(tag, "-")
		if l, ok := ParseLang(primary); ok {
			return l
		}
	}
	return English
}

// Decimal writes f with places decimals, with a decimal comma in Finnish.
func (l Lang) Decimal(f float64, places int) string {
	s := strconv.FormatFloat(f, 'f', places, 64)
	if l == Finnish {
		return strings.Replace(s, ".", ",", 1)
	}
	return s
}

// HoursMinutes writes a duration as h:mm, rounded to the minute.
func HoursMinutes(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	return fmt.Sprintf("%d:%02d", m/60, m%60)
}

// MinutesSeconds writes a duration as m:ss, rounded to the second.
func MinutesSeconds(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
