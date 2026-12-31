package torrent

import (
	"crypto/sha1"
	"testing"
)

func TestOpenSampleTorrent(t *testing.T) {
	tf, err := Open("../testdata/sample.torrent")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if tf.Announce == "" {
		t.Error("expected non-empty Announce")
	}
	if tf.Name == "" {
		t.Error("expected non-empty Name")
	}
	if tf.Length <= 0 {
		t.Errorf("expected positive Length, got %d", tf.Length)
	}
	if tf.PieceLength <= 0 {
		t.Errorf("expected positive PieceLength, got %d", tf.PieceLength)
	}
	if len(tf.PieceHashes) == 0 {
		t.Error("expected non-empty PieceHashes")
	}

	var zeroHash [20]byte
	if tf.InfoHash == zeroHash {
		t.Error("expected non-zero InfoHash")
	}
}

func TestSplitPieceHashes(t *testing.T) {
	t.Run("valid 40 bytes", func(t *testing.T) {
		raw := make([]byte, 40)
		raw[0] = 0xAA
		raw[20] = 0xBB

		hashes, err := splitPieceHashes(raw)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(hashes) != 2 {
			t.Fatalf("expected 2 hashes, got %d", len(hashes))
		}
		if hashes[0][0] != 0xAA || hashes[1][0] != 0xBB {
			t.Error("hash bytes do not match expected values")
		}
	})

	t.Run("invalid length", func(t *testing.T) {
		raw := make([]byte, 21)
		if _, err := splitPieceHashes(raw); err == nil {
			t.Error("expected error for length not divisible by 20, got nil")
		}
	})
}

func TestExtractInfoHash(t *testing.T) {
	infoBytes := []byte("d6:lengthi1024e4:name4:test12:piece lengthi256e6:pieces20:01234567890123456789e")
	torrentBytes := append([]byte("d8:announce15:http://test.com4:info"), infoBytes...)
	torrentBytes = append(torrentBytes, 'e')

	expected := sha1.Sum(infoBytes)

	got, err := extractInfoHash(torrentBytes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != expected {
		t.Errorf("expected hash %x, got %x", expected, got)
	}

	t.Run("missing info dict", func(t *testing.T) {
		data := []byte("d8:announce15:http://test.come")
		if _, err := extractInfoHash(data); err == nil {
			t.Error("expected error when info dict is missing")
		}
	})
}
