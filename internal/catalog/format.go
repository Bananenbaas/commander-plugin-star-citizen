package catalog

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Bananenbaas/commander-plugins/protocol"

	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

const (
	colorLow = "#FF9000"
	colorBad = "#FF2020"

	colorSwitchedOff = "#8A93A0"

	stateHigh = "high"
	stateHalf = "half"
	stateLow  = "low"
	stateOff  = "off"

	lowBelowPercent = 50
	badBelowPercent = 25
)

const (
	speedOfLightMetersPerSecond = 299_792_458
	altitudeDoesNotApplyMeters  = 1_000_000
	maxRadarAltitudeMeters      = altitudeDoesNotApplyMeters - 1
	maxSeaLevelAltitudeMeters   = 99_999_999
	maxQuantumDistanceMeters    = 1e12
	maxETASeconds               = 99*60 + 59
	maxTimeLeftSeconds          = 999*3600 + 59*60 + 59
	maxBodyTempCelsius          = 100
	absoluteZeroCelsius         = -273
	maxOutsideTempCelsius       = 9_999
	maxGForce                   = 999
	maxHeadingDegrees           = 360
	maxPressureHectopascals     = 999_999
	maxDensity                  = 9_999
	maxRadiation                = 999_999
	maxHeartRate                = 999
	maxFramesPerSecond          = 9_999
	maxFrameTimeMs              = 99_999
	maxMemoryGigabytes          = 9_999
	maxHitches                  = 999_999
	maxCreditsAUEC              = 999_999_999_999
	maxCrimeStat                = 9
	maxObjectives               = 999
	maxPresetNumber             = 99
	maxCharges                  = 99_999
	lastUnixMsWithFourDigitYear = 253_402_300_799_999
)

const (
	minMetersPerSecondShownInKm = 10_000
	minMetersShownInKm          = 10_000
	uninjuredHealth             = 100
	coarsePercentStep           = 5
	hectopascalsPerAtmosphere   = 1013.25
	mebibytesPerGigabyte        = 1024
	digitsOfALongNumber         = 6
	longestMakerCode            = 4
	mostPlacesShown             = 16
	longestRawName              = 256
)

var unknownNaN = math.NaN()

func finite(n float64) float64 {
	if math.IsInf(n, 0) {
		return unknownNaN
	}
	return n
}

func ifSent[N realNumber](n *N) float64 {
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

func percentText(t *texts.Texts, part float64) string {
	if p, ok := percent(part); ok {
		return t.Fill(texts.Percent, strconv.Itoa(p))
	}
	return ""
}

func level(t *texts.Texts, part float64) shown {
	p, ok := percent(part)
	if !ok {
		return shown{}
	}
	l := shown{text: percentText(t, part), state: stateHigh}
	switch {
	case p < badBelowPercent:
		l.color, l.state = colorBad, stateLow
	case p < lowBelowPercent:
		l.color, l.state = colorLow, stateHalf
	}
	return l
}

func coarsePercentText(t *texts.Texts, part float64) string {
	return percentText(t, math.Round(part*100/coarsePercentStep)*coarsePercentStep/100)
}

func withUnit(t *texts.Texts, number string, unit texts.Word) string {
	return t.Fill(texts.Quantity, number, t.Words[unit])
}

func signedNumber(t *texts.Texts, isNegative bool, digits string) string {
	if isNegative {
		return t.Fill(texts.Negative, digits)
	}
	return digits
}

func speedText(t *texts.Texts, metersPerSecond float64) string {
	return signedSpeedText(t, false, metersPerSecond)
}

func verticalSpeedText(t *texts.Texts, metersPerSecond float64) string {
	isDown := math.Round(metersPerSecond) < 0
	if isDown {
		metersPerSecond = -metersPerSecond
	}
	return signedSpeedText(t, isDown, metersPerSecond)
}

func signedSpeedText(t *texts.Texts, isNegative bool, metersPerSecond float64) string {
	n, ok := whole(metersPerSecond, speedOfLightMetersPerSecond)
	switch {
	case !ok:
		return ""
	case n < minMetersPerSecondShownInKm:
		return withUnit(t, signedNumber(t, isNegative, strconv.Itoa(n)), texts.MetersPerSecond)
	}
	kilometers := withThousandsSeparators(t, int64(math.Round(float64(n)/1000)))
	return withUnit(t, signedNumber(t, isNegative, kilometers), texts.KilometersPerSecond)
}

func radarAltitudeText(t *texts.Texts, meters float64) string {
	return altitudeText(t, false, meters, maxRadarAltitudeMeters)
}

func seaLevelAltitudeText(t *texts.Texts, meters float64) string {
	isBelow := math.Round(meters) < 0
	if isBelow {
		meters = -meters
	}
	return altitudeText(t, isBelow, meters, maxSeaLevelAltitudeMeters)
}

func altitudeText(t *texts.Texts, isNegative bool, meters, limit float64) string {
	n, ok := whole(meters, limit)
	switch {
	case !ok:
		return ""
	case n < minMetersShownInKm:
		return withUnit(t, signedNumber(t, isNegative, strconv.Itoa(n)), texts.Meters)
	}
	return withUnit(t, signedNumber(t, isNegative, decimal(t, float64(n)/1000, 1)), texts.Kilometers)
}

func etaText(t *texts.Texts, seconds float64) string {
	if n, ok := whole(seconds, maxETASeconds); ok {
		return t.Fill(texts.MinutesAndSeconds, strconv.Itoa(n/60), twoDigits(n%60))
	}
	return ""
}

func isShownAsETA(seconds float64) bool {
	_, ok := whole(seconds, maxETASeconds)
	return ok
}

func timeLeftText(t *texts.Texts, milliseconds int64) string {
	if milliseconds < 0 || milliseconds/1000 > maxTimeLeftSeconds {
		return ""
	}
	left := int(milliseconds / 1000)
	hours, minutes, seconds := left/3600, left/60%60, left%60
	if hours > 0 {
		return t.Fill(texts.HoursMinutesAndSeconds, strconv.Itoa(hours), twoDigits(minutes), twoDigits(seconds))
	}
	return t.Fill(texts.MinutesAndSeconds, strconv.Itoa(minutes), twoDigits(seconds))
}

func twoDigits(n int) string { return fmt.Sprintf("%02d", n) }

func headingText(t *texts.Texts, degrees float64) string {
	if n, ok := whole(degrees, maxHeadingDegrees); ok {
		return t.Fill(texts.Degrees, strconv.Itoa(n%maxHeadingDegrees))
	}
	return ""
}

type quantity struct {
	low, high float64
	decimals  int
	unit      texts.Word
}

func (q quantity) text(t *texts.Texts, n float64) string {
	n = roundedTo(n, q.decimals)
	if !(n >= q.low && n <= q.high) {
		return ""
	}
	number := signedNumber(t, n < 0, decimal(t, math.Abs(n), q.decimals))
	if q.unit == "" {
		return number
	}
	return withUnit(t, number, q.unit)
}

var (
	gForceText             = quantity{low: -maxGForce, high: maxGForce, decimals: 1, unit: texts.GForce}.text
	gravityText            = quantity{high: maxGForce, decimals: 2, unit: texts.GForce}.text
	densityText            = quantity{high: maxDensity, decimals: 3, unit: texts.KilogramsPerCubicMeter}.text
	radiationText          = quantity{high: maxRadiation, decimals: 3}.text
	heartRateText          = quantity{high: maxHeartRate, unit: texts.BeatsPerMinute}.text
	bodyTemperatureText    = quantity{high: maxBodyTempCelsius, unit: texts.DegreesCelsius}.text
	outsideTemperatureText = quantity{low: absoluteZeroCelsius, high: maxOutsideTempCelsius, unit: texts.DegreesCelsius}.text
	framesPerSecondText    = quantity{high: maxFramesPerSecond, unit: texts.FramesPerSecond}.text
	frameTimeText          = quantity{high: maxFrameTimeMs, decimals: 1, unit: texts.Milliseconds}.text
	pingText               = quantity{high: maxFrameTimeMs, unit: texts.Milliseconds}.text
	hitchesText            = quantity{high: maxHitches}.text
)

func pressureText(t *texts.Texts, atmospheres float64) string {
	return quantity{high: maxPressureHectopascals, unit: texts.Hectopascals}.text(t, atmospheres*hectopascalsPerAtmosphere)
}

func memoryText(t *texts.Texts, mebibytes float64) string {
	return quantity{high: maxMemoryGigabytes, decimals: 1, unit: texts.Gigabytes}.text(t, mebibytes/mebibytesPerGigabyte)
}

func packetLossText(t *texts.Texts, percent float64) string {
	number := quantity{decimals: 1, high: 100}.text(t, percent)
	if number == "" {
		return ""
	}
	return t.Fill(texts.Percent, number)
}

type scale struct {
	size     float64
	decimals int
	unit     texts.Word
}

func distanceText(t *texts.Texts, meters float64) string {
	return scaled(t, meters, maxQuantumDistanceMeters,
		scale{1e3, 0, texts.Kilometers}, scale{1e6, 1, texts.Megameters}, scale{1e9, 2, texts.Gigameters})
}

func dataRateText(t *texts.Texts, bitsPerSecond float64) string {
	return scaled(t, bitsPerSecond, math.MaxUint32,
		scale{1e3, 0, texts.KilobitsPerSecond}, scale{1e6, 1, texts.MegabitsPerSecond})
}

func scaled(t *texts.Texts, n, limit float64, smallestFirst ...scale) string {
	if !(n >= 0 && n <= limit) {
		return ""
	}
	for i, s := range smallestFirst {
		if shown := roundedTo(n/s.size, s.decimals); shown < 1000 || i == len(smallestFirst)-1 {
			return withUnit(t, decimal(t, shown, s.decimals), s.unit)
		}
	}
	return ""
}

func roundedTo(n float64, decimals int) float64 {
	const positiveZero = 0
	power := math.Pow10(decimals)
	return math.Round(n*power)/power + positiveZero
}

func decimal(t *texts.Texts, n float64, decimals int) string {
	return strings.Replace(strconv.FormatFloat(n, 'f', decimals, 64), ".", t.Words[texts.DecimalPoint], 1)
}

var months = [...]texts.Word{
	texts.January, texts.February, texts.March, texts.April, texts.May, texts.June,
	texts.July, texts.August, texts.September, texts.October, texts.November, texts.December,
}

func dateAndTimeText(t *texts.Texts, unixMs int64) string {
	if unixMs <= 0 || unixMs > lastUnixMsWithFourDigitYear {
		return ""
	}
	at := time.UnixMilli(unixMs).UTC()
	month := t.Words[months[at.Month()-1]]
	return t.Fill(texts.DateAndTime, strconv.Itoa(at.Day()), month, strconv.Itoa(at.Year()), timeOfDay(t, at))
}

func serverTimeText(t *texts.Texts, unixMs int64) string {
	if unixMs <= 0 || unixMs > lastUnixMsWithFourDigitYear {
		return ""
	}
	return t.Fill(texts.UTCTime, timeOfDay(t, time.UnixMilli(unixMs).UTC()))
}

func timeOfDay(t *texts.Texts, at time.Time) string {
	return t.Fill(texts.TimeOfDay, twoDigits(at.Hour()), twoDigits(at.Minute()))
}

func creditsText(t *texts.Texts, balance int64) string {
	if balance <= 0 || balance > maxCreditsAUEC {
		return ""
	}
	return withThousandsSeparators(t, balance)
}

func withThousandsSeparators(t *texts.Texts, n int64) string {
	text := strconv.FormatInt(n, 10)
	for i := len(text) - 3; i > 0; i -= 3 {
		text = text[:i] + t.Words[texts.ThousandsSeparator] + text[i:]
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
	name, class = startOfName(name), startOfName(class)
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

func readableName(name string) string {
	name = startOfName(name)
	isTechnical := !strings.Contains(name, " ") && strings.Contains(name, "_") || strings.Trim(name, "0123456789") == ""
	if !isTechnical {
		return name
	}
	words := strings.FieldsFunc(name, func(r rune) bool { return r == '_' })
	if last := len(words) - 1; last >= 0 && len(words[last]) >= digitsOfALongNumber && isDigits(words[last]) {
		words = words[:last]
	}
	if len(words) > 0 && isMakerCode(words[0]) {
		words = words[1:]
	}
	readable := strings.Join(words, " ")
	if !strings.ContainsFunc(readable, unicode.IsLetter) {
		return ""
	}
	return readable
}

func isMakerCode(word string) bool {
	return len(word) <= longestMakerCode && strings.Trim(word, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") == ""
}

func isDigits(s string) bool { return s != "" && strings.Trim(s, "0123456789") == "" }

func isNumberSuffix(s string) bool {
	digits, ok := strings.CutPrefix(s, "_")
	return ok && isDigits(digits)
}

func isUnseen(r rune) bool {
	return unicode.IsControl(r) || unicode.In(r, unicode.Bidi_Control, unicode.Zl, unicode.Zp)
}

func clean(s string) string { return cleanUpTo(protocol.MaxText, s) }

func startOfName(s string) string { return cleanUpTo(longestRawName, s) }

func cleanUpTo(limit int, s string) string {
	var b strings.Builder
	b.Grow(min(len(s), limit*utf8.UTFMax))
	for count := 0; s != "" && count < limit; {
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
