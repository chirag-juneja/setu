package bencode

import (
	"os"
	"strings"
	"testing"
)

func TestDecodeInt(t *testing.T) {
	val, err := Decode(strings.NewReader("i42e"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, ok := val.(int64)
	if !ok {
		t.Fatalf("expected int64, got %T", val)
	}
	if got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}
}

func TestDecodeString(t *testing.T) {
	val, err := Decode(strings.NewReader("4:setu"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, ok := val.(string)
	if !ok {
		t.Fatalf("expected string, got %T", val)
	}
	if got != "setu" {
		t.Fatalf("expected setu, got %s", got)
	}
}

func TestDecodeList(t *testing.T) {
	val, err := Decode(strings.NewReader("l4:setui42ee"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, ok := val.([]any)
	if !ok {
		t.Fatalf("expected []any, got %T", val)
	}
	if len(got) != 2 {
		t.Fatalf("expected length 2, got %d", len(got))
	}
	if got[0] != "setu" || got[1] != int64(42) {
		t.Fatalf("unexpected list values: %v", got)
	}
}

func TestDecodeDict(t *testing.T) {
	val, err := Decode(strings.NewReader("d4:name4:setue"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, ok := val.(map[string]any)
	if !ok {
		t.Fatalf("expected map[string]any, got %T", val)
	}
	if got["name"] != "setu" {
		t.Fatalf("expected setu, got %v", got["name"])
	}
}

func TestDecodeSampleTorrent(t *testing.T) {
	file, err := os.Open("../testdata/sample.torrent")
	if err != nil {
		t.Fatalf("failed to open sample.torrent: %v", err)
	}
	defer file.Close()

	val, err := Decode(file)
	if err != nil {
		t.Fatalf("failed to decode sample.torrent: %v", err)
	}

	dict, ok := val.(map[string]any)
	if !ok {
		t.Fatalf("expected root dictionary, got %T", val)
	}

	announce, ok := dict["announce"].(string)
	if !ok {
		t.Fatalf("expected announce string, got %T", dict["announce"])
	}
	t.Logf("announce: %s", announce)
}
