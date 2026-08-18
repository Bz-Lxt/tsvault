package event

func FilterKind(evs []Event, kind string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Kind == kind {
			out = append(out, ev)
		}
	}
	return out
}

func FilterNote(evs []Event, note string) []Event {
	out := make([]Event, 0, len(evs))
	for _, ev := range evs {
		if ev.Note == note {
			out = append(out, ev)
		}
	}
	return out
}

func Kinds(evs []Event) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(evs))
	for _, ev := range evs {
		if !seen[ev.Kind] {
			seen[ev.Kind] = true
			out = append(out, ev.Kind)
		}
	}
	return out
}

func LatestOf(evs []Event, kind string) (Event, bool) {
	for i := len(evs) - 1; i >= 0; i-- {
		if evs[i].Kind == kind {
			return evs[i], true
		}
	}
	return Event{}, false
}
