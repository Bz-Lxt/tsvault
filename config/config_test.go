package config

import "testing"

func TestNormalize(t *testing.T) {
	c, err := Normalize(Config{Dir: " data ", Addr: ":8080", Web: "web"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Dir != "data" || c.Addr != ":8080" || c.Web != "web" {
		t.Fatalf("norm: %+v", c)
	}
	if _, err := Normalize(Config{Addr: "bad"}); err == nil {
		t.Fatal("expected addr error")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("TSVAULT_DIR", "/x")
	t.Setenv("TSVAULT_ADDR", ":9090")
	c := FromEnv(Config{Dir: "data", Addr: ":8080", Web: "web"})
	if c.Dir != "/x" || c.Addr != ":9090" {
		t.Fatalf("env: %+v", c)
	}
}

func TestPathsAndValidate(t *testing.T) {
	if SQLitePath("d") != "d/series.sqlite" {
		t.Fatal("sqlite path")
	}
	if WALPath("d") != "d/journal.wal" {
		t.Fatal("wal path")
	}
	if !ValidDir("data") || ValidDir("/") || ValidDir("a\x00b") {
		t.Fatal("valid dir")
	}
	if !ValidAddr(":8080") || ValidAddr("no port") {
		t.Fatal("valid addr")
	}
	if CleanAddr("  ") != ":8080" {
		t.Fatal("clean addr")
	}
}
