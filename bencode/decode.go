package bencode

import (
	"bufio"
	"errors"
	"io"
	"strconv"
)

func Decode(r io.Reader) (any, error) {
	br := bufio.NewReader(r)
	return decodeValue(br)
}

func decodeValue(r *bufio.Reader) (any, error) {
	b, err := r.Peek(1)
	if err != nil {
		return nil, err
	}
	switch b[0] {
	case 'i':
		return decodeInt(r)
	case 'l':
		return decodeList(r)
	case 'd':
		return decodeDict(r)
	default:
		if b[0] >= '0' && b[0] <= '9' {
			return decodeString(r)
		}
		return nil, errors.New("invalid bencode prefix")
	}
}

func decodeInt(r *bufio.Reader) (int64, error) {
	_, err := r.ReadByte()
	if err != nil {
		return 0, err
	}
	data, err := r.ReadBytes('e')
	if err != nil {
		return 0, err
	}
	numStr := string(data[:len(data)-1])
	return strconv.ParseInt(numStr, 10, 64)
}

func decodeString(r *bufio.Reader) (string, error) {
	lenBytes, err := r.ReadBytes(':')
	if err != nil {
		return "", err
	}
	length, err := strconv.ParseInt(string(lenBytes[:len(lenBytes)-1]), 10, 64)
	if err != nil {
		return "", err
	}
	buf := make([]byte, length)
	_, err = io.ReadFull(r, buf)
	if err != nil {
		return "", err
	}
	return string(buf), nil
}

func decodeList(r *bufio.Reader) ([]any, error) {
	_, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	var list []any
	for {
		b, err := r.Peek(1)
		if err != nil {
			return nil, err
		}
		if b[0] == 'e' {
			_, _ = r.ReadByte()
			return list, nil
		}
		val, err := decodeValue(r)
		if err != nil {
			return nil, err
		}
		list = append(list, val)
	}
}

func decodeDict(r *bufio.Reader) (map[string]any, error) {
	_, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	dict := make(map[string]any)
	for {
		b, err := r.Peek(1)
		if err != nil {
			return nil, err
		}
		if b[0] == 'e' {
			_, _ = r.ReadByte()
			return dict, nil
		}
		key, err := decodeString(r)
		if err != nil {
			return nil, err
		}
		val, err := decodeValue(r)
		dict[key] = val
	}
}
