package wal

import (
	"path/filepath"
	"testing"
)

func TestEncodeDecode(t *testing.T) {
	rec := Record{Op: "write", Seq: 7, Body: []byte(`{"x":1}`), Stamp: "now"}
	frame, err := Encode(rec)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(frame)
	if err != nil {
		t.Fatal(err)
	}
	if got.Op != rec.Op || got.Seq != rec.Seq || string(got.Body) != string(rec.Body) {
		t.Fatalf("decode: %+v", got)
	}
}

func TestJournalAppendReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.wal")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append(Record{Op: "write", Body: []byte(`"a"`), Stamp: "s1"}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(Record{Op: "write", Body: []byte(`"b"`), Stamp: "s2"}); err != nil {
		t.Fatal(err)
	}
	recs, err := ReplayFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("recs: %d", len(recs))
	}
	if recs[1].Seq != 2 {
		t.Fatalf("seq: %d", recs[1].Seq)
	}
	if LastSeq(recs) != 2 {
		t.Fatal("lastseq")
	}
}

func TestJournalTruncate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.wal")
	j, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	for i := 0; i < 5; i++ {
		if err := j.Append(Record{Op: "write", Body: []byte(`"x"`), Stamp: "s"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := j.TruncatePrefix(3); err != nil {
		t.Fatal(err)
	}
	recs, err := ReplayFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 3 {
		t.Fatalf("after truncate: %d", len(recs))
	}
}

func TestVerifyAndMerge(t *testing.T) {
	recs := []Record{{Op: "write", Seq: 1}, {Op: "write", Seq: 2}}
	if err := Verify(recs); err != nil {
		t.Fatal(err)
	}
	bad := []Record{{Op: "write", Seq: 1}, {Op: "write", Seq: 1}}
	if err := Verify(bad); err == nil {
		t.Fatal("expected verify error")
	}
	merged := MergeSorted(recs, []Record{{Op: "write", Seq: 3}})
	if len(merged) != 3 {
		t.Fatalf("merge: %d", len(merged))
	}
	if !IsMonotonic(recs) {
		t.Fatal("monotonic")
	}
	rep := Summarize(recs)
	if rep.Records != 2 || rep.FirstSeq != 1 || rep.LastSeq != 2 {
		t.Fatalf("summarize: %+v", rep)
	}
}

func TestChecksumStable(t *testing.T) {
	recs := []Record{{Op: "write", Seq: 1, Body: []byte("a")}}
	c1 := Checksum(recs)
	c2 := Checksum(recs)
	if c1 != c2 {
		t.Fatal("checksum unstable")
	}
}
