package catalog

import (
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

type (
	show    func(*view) (text, color string)
	reading func(*view) float64
)

type realNumber interface {
	~int64 | ~uint32 | ~float32 | ~float64
}

func number[Part any, N realNumber](from func(*view) *Part, get func(*Part) N) reading {
	return func(v *view) float64 {
		p := from(v)
		if p == nil {
			return unknownNaN
		}
		return finite(float64(get(p)))
	}
}

func numberIfSent[Part any, N realNumber](from func(*view) *Part, get func(*Part) *N) reading {
	return func(v *view) float64 {
		p := from(v)
		if p == nil {
			return unknownNaN
		}
		return ifSent(get(p))
	}
}

func percentage(read reading) show {
	return func(v *view) (string, string) { return percentText(v.texts, read(v)), "" }
}

func coloredLevel(read reading) show {
	return func(v *view) (string, string) { return level(v.texts, read(v)) }
}

func coarsePercentage(read reading) show {
	return func(v *view) (string, string) { return coarsePercentText(v.texts, read(v)), "" }
}

func measured(read reading, write func(*texts.Texts, float64) string) show {
	return func(v *view) (string, string) { return write(v.texts, read(v)), "" }
}

func gameText[Part any](from func(*view) *Part, get func(*Part) string) show {
	return composedText(from, func(_ *texts.Texts, p *Part) string { return get(p) })
}

func composedText[Part any](from func(*view) *Part, compose func(*texts.Texts, *Part) string) show {
	return func(v *view) (string, string) {
		p := from(v)
		if p == nil {
			return "", ""
		}
		return clean(compose(v.texts, p)), ""
	}
}

func oneOfTwo[Part any](from func(*view) *Part, get func(*Part) bool, whenTrue, whenFalse texts.Word) show {
	return func(v *view) (string, string) {
		p := from(v)
		switch {
		case p == nil:
			return "", ""
		case get(p):
			return v.texts.Words[whenTrue], ""
		}
		return v.texts.Words[whenFalse], ""
	}
}

func onOrOff[Part any](from func(*view) *Part, get func(*Part) bool) show {
	return oneOfTwo(from, get, texts.On, texts.Off)
}

func yesOrNo[Part any](from func(*view) *Part, get func(*Part) bool) show {
	return oneOfTwo(from, get, texts.Yes, texts.No)
}

func setting(get func(*pb.VehicleFlightSettings) *pb.Availability) show {
	return onOrOff(switchableSetting(get), (*pb.Availability).GetActive)
}

func switchableSetting(get func(*pb.VehicleFlightSettings) *pb.Availability) func(*view) *pb.Availability {
	return func(v *view) *pb.Availability {
		if s := get(flightSettings(v)); s.GetEnabled() {
			return s
		}
		return nil
	}
}

func state[Part any, State comparable](from func(*view) *Part, get func(*Part) State, words map[State]texts.Word) show {
	return func(v *view) (string, string) {
		p := from(v)
		if p == nil {
			return "", ""
		}
		return v.texts.Words[words[get(p)]], ""
	}
}
