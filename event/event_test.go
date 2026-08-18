package event

import "testing"

func TestBusPublishList(t *testing.T) {
	b := New(4)
	b.Publish(Event{Kind: "write", ID: "1"})
	b.Publish(Event{Kind: "query", ID: "2"})
	if b.Len() != 2 {
		t.Fatalf("len: %d", b.Len())
	}
	list := b.List()
	if len(list) != 2 || list[0].Kind != "write" {
		t.Fatalf("list: %+v", list)
	}
}

func TestBusRing(t *testing.T) {
	// New enforces a minimum capacity of 4; with cap 4, a 5th publish
	// overwrites the oldest and the ring stays at 4.
	b := New(4)
	b.Publish(Event{Kind: "a"})
	b.Publish(Event{Kind: "b"})
	b.Publish(Event{Kind: "c"})
	b.Publish(Event{Kind: "d"})
	b.Publish(Event{Kind: "e"})
	if b.Len() != 4 {
		t.Fatalf("len: %d", b.Len())
	}
	list := b.List()
	if list[0].Kind != "b" || list[3].Kind != "e" {
		t.Fatalf("ring: %+v", list)
	}
	b.Reset()
	if b.Len() != 0 {
		t.Fatal("reset")
	}
}

func TestFilter(t *testing.T) {
	evs := []Event{{Kind: "a"}, {Kind: "b"}, {Kind: "a"}}
	if len(FilterKind(evs, "a")) != 2 {
		t.Fatal("filter kind")
	}
	if len(Kinds(evs)) != 2 {
		t.Fatal("kinds")
	}
	if _, ok := LatestOf(evs, "b"); !ok {
		t.Fatal("latest")
	}
}

func TestNote(t *testing.T) {
	n := Note{Series: "cpu", Count: 3}
	if n.String() != "cpu|3" {
		t.Fatalf("note: %q", n.String())
	}
}
