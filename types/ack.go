package types

// WriteAck is returned by Write so the caller can confirm the commit sequence
// and the count of points that landed in the durable journal.
type WriteAck struct {
	Series string `json:"series"`
	Seq    uint64 `json:"seq"`
	Count  int    `json:"count"`
	Stamp  string `json:"stamp"`
}

// RollupAck is returned by Rollup describing how many raw points were folded
// into how many aggregate blocks.
type RollupAck struct {
	Series  string `json:"series"`
	Window  int    `json:"window"`
	Blocks  int    `json:"blocks"`
	Folded  int    `json:"folded"`
	Stamp   string `json:"stamp"`
}

// ExpireAck is returned by Expire reporting what was dropped.
type ExpireAck struct {
	Points int    `json:"points"`
	Blocks int    `json:"blocks"`
	Before int64  `json:"before"`
	Stamp  string `json:"stamp"`
}

// RestoreAck is returned by Restore reporting how many journal records were
// replayed into the store.
type RestoreAck struct {
	Records int    `json:"records"`
	Points  int    `json:"points"`
	LastSeq uint64 `json:"last_seq"`
	Stamp   string `json:"stamp"`
}
