package catalog

import (
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/pb"
	"github.com/Bananenbaas/commander-plugin-star-citizen/internal/texts"
)

type (
	show    func(*view) shown
	reading func(*view) float64
)

type shown struct{ text, color, state string }

func inState(v *view, word texts.Word) shown {
	return shown{text: v.texts.Words[word], state: stateNames[word]}
}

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
	return func(v *view) shown { return shown{text: percentText(v.texts, read(v))} }
}

func coloredLevel(read reading) show {
	return withoutState(func(v *view) shown { return level(v.texts, read(v)) })
}

func coarsePercentage(read reading) show {
	return func(v *view) shown { return shown{text: coarsePercentText(v.texts, read(v))} }
}

func measured(read reading, write func(*texts.Texts, float64) string) show {
	return func(v *view) shown { return shown{text: write(v.texts, read(v))} }
}

func gameText[Part any](from func(*view) *Part, get func(*Part) string) show {
	return composedText(from, func(_ *texts.Texts, p *Part) string { return get(p) })
}

func composedText[Part any](from func(*view) *Part, compose func(*texts.Texts, *Part) string) show {
	return func(v *view) shown {
		p := from(v)
		if p == nil {
			return shown{}
		}
		return shown{text: clean(compose(v.texts, p))}
	}
}

func oneOfTwo[Part any](from func(*view) *Part, get func(*Part) bool, whenTrue, whenFalse texts.Word) show {
	return func(v *view) shown {
		p := from(v)
		switch {
		case p == nil:
			return shown{}
		case get(p):
			return inState(v, whenTrue)
		}
		return inState(v, whenFalse)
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
	return func(v *view) shown {
		p := from(v)
		if p == nil {
			return shown{}
		}
		return inState(v, words[get(p)])
	}
}

func withoutState(all show) show {
	return func(v *view) shown {
		one := all(v)
		one.state = ""
		return one
	}
}
