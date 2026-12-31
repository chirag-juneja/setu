package torrent

import (
	"bytes"
	"crypto/sha1"
	"errors"
	"os"
	"strconv"

	"github.com/chirag-juneja/setu/bencode"
)

type TorrentFile struct {
	Announce    string
	InfoHash    [20]byte
	PieceHashes [][20]byte
	PieceLength int64
	Length      int64
	Name        string
}

func Open(path string) (*TorrentFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	val, err := bencode.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	root, ok := val.(map[string]any)
	if !ok {
		return nil, errors.New("Parsing Error: torrent file root must be a dictionary")
	}

	announce, ok := root["announce"].(string)
	if !ok {
		return nil, errors.New("Parsing Error: missing or invalid announce")
	}

	info, ok := root["info"].(map[string]any)
	if !ok {
		return nil, errors.New("Parsing Error: missing or invalid info dictionary")
	}

	name, ok := info["name"].(string)
	if !ok {
		return nil, errors.New("Parsing Error: missing or invalid info.name")
	}

	length, ok := info["length"].(int64)
	if !ok {
		return nil, errors.New("Parsing Error: missing or invalid info.length")
	}

	pieceLength, ok := info["piece length"].(int64)
	if !ok {
		return nil, errors.New("Parsing Error: missing or invalid info.piece length")
	}

	piecesRaw, ok := info["pieces"].(string)
	if !ok {
		return nil, errors.New("Parsing Error: missing or invalid info.pieces")
	}

	pieceHashes, err := splitPieceHashes([]byte(piecesRaw))
	if err != nil {
		return nil, err
	}

	infoHash, err := extractInfoHash(data)
	if err != nil {
		return nil, err
	}

	return &TorrentFile{
		Announce:    announce,
		InfoHash:    infoHash,
		PieceHashes: pieceHashes,
		PieceLength: pieceLength,
		Length:      length,
		Name:        name,
	}, nil
}

func splitPieceHashes(raw []byte) ([][20]byte, error) {
	const hashLength = 20
	if len(raw)%hashLength != 0 {
		return nil, errors.New("Parsing Error: pieces length is not a multiple of 20")
	}
	numHashes := len(raw) / hashLength
	hashes := make([][20]byte, numHashes)
	for i := 0; i < numHashes; i++ {
		copy(hashes[i][:], raw[i*hashLength:(i+1)*hashLength])
	}
	return hashes, nil
}

func extractInfoHash(data []byte) ([20]byte, error) {
	var zeros [20]byte
	if len(data) == 0 || data[0] != 'd' {
		return zeros, errors.New("Parsing Error: torrent root must start with 'd'")
	}
	pos := 1
	for pos < len(data) && data[pos] != 'e' {
		key, nextPos, err := readRawString(data, pos)
		if err != nil {
			return zeros, nil
		}
		pos = nextPos
		if key == "info" {
			endPos, err := skipValue(data, pos)
			if err != nil {
				return zeros, nil
			}
			return sha1.Sum(data[pos:endPos]), nil
		}
		pos, err = skipValue(data, pos)
		if err != nil {
			return zeros, err
		}

	}
	return zeros, errors.New("Parsing Error: info dictionary not found")
}

func readRawString(data []byte, pos int) (string, int, error) {
	colonIndex := bytes.IndexByte(data[pos:], ':')
	if colonIndex == -1 {
		return "", 0, errors.New("Parsing Error: invalid bencode string: missing ':'")
	}

	length, err := strconv.Atoi(string(data[pos : pos+colonIndex]))
	if err != nil || length < 0 {
		return "", 0, errors.New("Parsing Error: invalid bencode string length")
	}
	start := pos + colonIndex + 1
	end := start + length
	if end > len(data) {
		return "", 0, errors.New("Parsing Error: bencode string out of bounds")
	}
	return string(data[start:end]), end, nil
}

func skipValue(data []byte, pos int) (int, error) {
	if pos >= len(data) {
		return 0, errors.New("Parsing Error: unxpected end of bencode data")
	}

	switch data[pos] {
	case 'i':
		end := bytes.IndexByte(data[pos:], 'e')
		if end == -1 {
			return 0, errors.New("Parsing Error: unterminated bencode integer")
		}
		return pos + end + 1, nil
	case 'l':
		pos++
		for pos < len(data) && data[pos] != 'e' {
			var err error
			pos, err = skipValue(data, pos)
			if err != nil {
				return 0, err
			}
		}
		if pos >= len(data) {
			return 0, errors.New("Parsing Error: undeterminated bencode list")
		}
		return pos + 1, nil
	case 'd':
		pos++
		for pos < len(data) && data[pos] != 'e' {
			_, nextPos, err := readRawString(data, pos)
			if err != nil {
				return 0, err
			}
			pos, err = skipValue(data, nextPos)
			if err != nil {
				return 0, err
			}
		}
		if pos >= len(data) {
			return 0, errors.New("Parsing Error: undeterminated bencode dictionary")
		}
		return pos + 1, nil
	default:
		if data[pos] >= '0' && data[pos] <= '9' {
			_, nextPos, err := readRawString(data, pos)
			return nextPos, err
		}
		return 0, errors.New("Parsing Error: invalid bencode value prefix")
	}
}
