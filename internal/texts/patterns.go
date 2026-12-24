package texts

import "strings"

const (
	Percent                Word = "pattern_percent"
	Degrees                Word = "pattern_degrees"
	Quantity               Word = "pattern_quantity"
	Negative               Word = "pattern_negative"
	PartOfTotal            Word = "pattern_part_of_total"
	PlaceInPlace           Word = "pattern_place_in_place"
	MinutesAndSeconds      Word = "pattern_minutes_and_seconds"
	HoursMinutesAndSeconds Word = "pattern_hours_minutes_and_seconds"
	TimeOfDay              Word = "pattern_time_of_day"
	UTCTime                Word = "pattern_utc_time"
	DateAndTime            Word = "pattern_date_and_time"
	QuantumTimeLeft        Word = "pattern_quantum_time_left"
)

var placeholders = map[Word][]string{
	Percent:                {"{number}"},
	Degrees:                {"{number}"},
	Quantity:               {"{number}", "{unit}"},
	Negative:               {"{number}"},
	PartOfTotal:            {"{part}", "{total}"},
	PlaceInPlace:           {"{outer}", "{inner}"},
	MinutesAndSeconds:      {"{minutes}", "{seconds}"},
	HoursMinutesAndSeconds: {"{hours}", "{minutes}", "{seconds}"},
	TimeOfDay:              {"{hours}", "{minutes}"},
	UTCTime:                {"{time}"},
	DateAndTime:            {"{day}", "{month}", "{year}", "{time}"},
	QuantumTimeLeft:        {"{time}"},
}

func (t *Texts) Fill(pattern Word, inOrderOfPlaceholders ...string) string {
	var pairs []string
	for i, placeholder := range placeholders[pattern] {
		pairs = append(pairs, placeholder, inOrderOfPlaceholders[i])
	}
	return strings.NewReplacer(pairs...).Replace(t.Words[pattern])
}
