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

const (
	colorGood = "#30E070"
	colorLow  = "#FF9000"
	colorBad  = "#FF2020"

	colorSwitchedOff = "#8A93A0"

	lowBelowPercent = 50
	badBelowPercent = 25
)

const (
	speedOfLightMetersPerSecond = 299_792_458
	altitudeDoesNotApplyMeters  = 1_000_000
	maxAltitudeMeters           = altitudeDoesNotApplyMeters - 1
	maxETASeconds               = 99*60 + 59
	maxBodyTempCelsius          = 100
	maxCreditsAUEC              = 999_999_999_999
	maxCrimeStat                = 9
)

const (
	minMetersPerSecondShownInKm = 10_000
	minMetersShownInKm          = 10_000
)

var unknownNaN = math.NaN()

func finite(n float64) float64 {
	if math.IsInf(n, 0) {
		return unknownNaN
	}
	return n
}

func optional(n *float32) float64 {
	if n == nil {
		return unknownNaN
	}
	return finite(float64(*n))
}

func current(g *pb.Gauge) float64 {
	if limit := finite(float64(g.GetMax())); limit > 0 {
		return finite(float64(g.GetCurrent()))
	}
	return unknownNaN
}

func part(g *pb.Gauge) float64 { return current(g) / float64(g.GetMax()) }

func whole(n, limit float64) (rounded int, ok bool) {
	n = math.Round(n)
	if n >= 0 && n <= limit {
		return int(n), true
	}
	return 0, false
}

func percent(part float64) (rounded int, ok bool) {
	return whole(min(max(part*100, 0), 100), 100)
}

func percentText(part float64) string {
	if p, ok := percent(part); ok {
		return strconv.Itoa(p) + "%"
	}
	return ""
}

func level(part float64) (text, color string) {
	p, ok := percent(part)
	switch {
	case !ok:
		return "", ""
	case p < badBelowPercent:
		color = colorBad
	case p < lowBelowPercent:
		color = colorLow
	default:
		color = colorGood
	}
	return percentText(part), color
}

func speedText(metersPerSecond float64) string {
	n, ok := whole(metersPerSecond, speedOfLightMetersPerSecond)
	switch {
	case !ok:
		return ""
	case n < minMetersPerSecondShownInKm:
		return strconv.Itoa(n) + " m/s"
	}
	return withThousandsSeparators(int64(math.Round(float64(n)/1000))) + " km/s"
}

func altitudeText(meters float64) string {
	n, ok := whole(meters, maxAltitudeMeters)
	switch {
	case !ok:
		return ""
	case n < minMetersShownInKm:
		return strconv.Itoa(n) + " m"
	}
	return strconv.FormatFloat(float64(n)/1000, 'f', 1, 64) + " km"
}

func etaText(seconds float64) string {
	if n, ok := whole(seconds, maxETASeconds); ok {
		return fmt.Sprintf("%d:%02d", n/60, n%60)
	}
	return ""
}

func bodyTempText(celsius float64) string {
	if n, ok := whole(celsius, maxBodyTempCelsius); ok {
		return strconv.Itoa(n) + " °C"
	}
	return ""
}

func creditsText(balance int64) string {
	if balance <= 0 || balance > maxCreditsAUEC {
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

func shipName(name, class string) string {
	number, internal := strings.CutPrefix(name, class)
	if class == "" || !internal || number != "" && !isNumberSuffix(number) {
		return name
	}
	if i := strings.LastIndexByte(name, '_'); i > 0 && isNumberSuffix(name[i:]) {
		name = name[:i]
	}
	if _, withoutMaker, ok := strings.Cut(name, "_"); ok && withoutMaker != "" {
		name = withoutMaker
	}
	return strings.ReplaceAll(name, "_", " ")
}

func isNumberSuffix(s string) bool {
	digits, ok := strings.CutPrefix(s, "_")
	return ok && digits != "" && strings.Trim(digits, "0123456789") == ""
}

func isUnseen(r rune) bool {
	return unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control, unicode.Zl, unicode.Zp)
}

func clean(s string) string {
	var b strings.Builder
	b.Grow(min(len(s), protocol.MaxText*utf8.UTFMax))
	for count := 0; s != "" && count < protocol.MaxText; {
		r, size := utf8.DecodeRuneInString(s)
		s = s[size:]
		invalid := r == utf8.RuneError && size == 1
		if invalid || isUnseen(r) || count == 0 && unicode.IsSpace(r) {
			continue
		}
		b.WriteRune(r)
		count++
	}
	return strings.TrimRightFunc(b.String(), unicode.IsSpace)
}
