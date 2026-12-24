package catalog

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
)

// The colors of a level, by the percentage that is shown.
const (
	colorGood = "#30E070"
	colorLow  = "#FF9000" // below lowPercent
	colorBad  = "#FF2020" // below badPercent

	lowPercent = 50
	badPercent = 25
)

// Numbers beyond these cannot be right, or say nothing on a button. They give
// an empty text.
const (
	speedOfLight    = 299_792_458
	kmPerSecondFrom = 10_000
	maxAltitude     = 999_999         // m; the game sends 1,000,000 for "does not apply"
	kmAltitude      = 10_000          // m; from here on in km
	maxETA          = 99*60 + 59      // s; a quantum travel takes minutes
	maxBodyTemp     = 100             // °C; and not below 0
	maxCredits      = 999_999_999_999 // aUEC
	maxCrimeStat    = 9               // the game's own scale ends at 5
)

// unknown stands for a number that the game did not send or that is not
// finite. Every comparison with it is false.
var unknown = math.NaN()

func finite(n float64) float64 {
	if math.IsInf(n, 0) {
		return unknown
	}
	return n
}

func optional(n *float32) float64 {
	if n == nil {
		return unknown
	}
	return finite(float64(*n))
}

// current gives the current value of a gauge, unknown without a maximum: a
// gauge that was not filled in is all zero.
func current(g *pb.Gauge) float64 {
	if limit := finite(float64(g.GetMax())); limit > 0 {
		return finite(float64(g.GetCurrent()))
	}
	return unknown
}

// part gives a gauge as a part of its maximum.
func part(g *pb.Gauge) float64 { return current(g) / float64(g.GetMax()) }

// whole rounds n. It is not ok when n is unknown or outside 0 to limit.
func whole(n, limit float64) (rounded int, ok bool) {
	n = math.Round(n)
	if n >= 0 && n <= limit {
		return int(n), true
	}
	return 0, false
}

// percent rounds a part of 1 to a percentage from 0 to 100.
func percent(part float64) (rounded int, ok bool) {
	return whole(min(max(part*100, 0), 100), 100)
}

func percentText(part float64) string {
	if p, ok := percent(part); ok {
		return strconv.Itoa(p) + "%"
	}
	return ""
}

// level gives a percentage with its color.
func level(part float64) (text, color string) {
	p, ok := percent(part)
	switch {
	case !ok:
		return "", ""
	case p < badPercent:
		color = colorBad
	case p < lowPercent:
		color = colorLow
	default:
		color = colorGood
	}
	return percentText(part), color
}

func speedText(speed float64) string {
	n, ok := whole(speed, speedOfLight)
	switch {
	case !ok:
		return ""
	case n < kmPerSecondFrom:
		return strconv.Itoa(n) + " m/s"
	}
	return withThousandsSeparators(int64(math.Round(float64(n)/1000))) + " km/s"
}

func altitudeText(meters float64) string {
	n, ok := whole(meters, maxAltitude)
	switch {
	case !ok:
		return ""
	case n < kmAltitude:
		return strconv.Itoa(n) + " m"
	}
	return strconv.FormatFloat(float64(n)/1000, 'f', 1, 64) + " km"
}

func etaText(seconds float64) string {
	if n, ok := whole(seconds, maxETA); ok {
		return fmt.Sprintf("%d:%02d", n/60, n%60)
	}
	return ""
}

func bodyTempText(celsius float64) string {
	if n, ok := whole(celsius, maxBodyTemp); ok {
		return strconv.Itoa(n) + " °C"
	}
	return ""
}

func creditsText(balance int64) string {
	if balance <= 0 || balance > maxCredits {
		return ""
	}
	return withThousandsSeparators(balance)
}

func withThousandsSeparators(n int64) string {
	text := strconv.FormatInt(n, 10)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + "," + text[i:]
	}
	return text
}

func crimeStatText(crimeStat uint32) string {
	if crimeStat > maxCrimeStat {
		return ""
	}
	return strconv.FormatUint(uint64(crimeStat), 10)
}

// shipName shortens an internal name, which the game sends for a ship without
// a display name: MISC_Prospector_877602860529 becomes Prospector. That is the
// class name, with or without the number of this one ship.
func shipName(name, class string) string {
	number, internal := strings.CutPrefix(name, class)
	if class == "" || !internal || number != "" && !isNumberSuffix(number) {
		return name
	}
	if i := strings.LastIndexByte(name, '_'); i > 0 && isNumberSuffix(name[i:]) {
		name = name[:i]
	}
	if _, model, ok := strings.Cut(name, "_"); ok && model != "" {
		name = model // without the maker
	}
	return strings.ReplaceAll(name, "_", " ")
}

// isNumberSuffix tells whether s is a "_" with only digits after it.
func isNumberSuffix(s string) bool {
	digits, ok := strings.CutPrefix(s, "_")
	return ok && digits != "" && strings.Trim(digits, "0123456789") == ""
}

// clean makes a text of the game ready to send: without control characters,
// invalid bytes and spaces around it, and not longer than Commander shows.
// Commander does the same, so texts that look the same there are the same here.
func clean(s string) string {
	var b strings.Builder
	b.Grow(min(len(s), protocol.MaxText*utf8.UTFMax))
	for count := 0; s != "" && count < protocol.MaxText; {
		r, size := utf8.DecodeRuneInString(s)
		s = s[size:]
		invalid := r == utf8.RuneError && size == 1
		if invalid || unicode.IsControl(r) || count == 0 && unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
		count++
	}
	return strings.TrimRightFunc(b.String(), unicode.IsSpace)
}
