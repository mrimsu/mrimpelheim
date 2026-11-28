package mrim

import (
	"encoding/binary"
	"fmt"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
)

type TextEncoding uint8

const (
	TextEncodingWinCyr TextEncoding = iota
	TextEncodingUTF16
)

var (
	winCyr  = charmap.Windows1251
	utf16LE = unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM)
)

func EncodeString(val string, enc TextEncoding) ([]byte, error) {
	out := make([]byte, 4)

	var raw []byte
	var err error
	switch enc {
	case TextEncodingWinCyr:
		raw, err = winCyr.NewEncoder().Bytes([]byte(val))
	case TextEncodingUTF16:
		raw, err = utf16LE.NewEncoder().Bytes([]byte(val))
	}
	if err != nil {
		return out, fmt.Errorf("%w: %w", ErrEncodeFail, err)
	}

	binary.LittleEndian.PutUint32(out, uint32(len(raw)))
	out = append(out, raw...)

	return out, nil
}

func DecodeString(buf []byte, off int, enc TextEncoding) (string, int, error) {
	if off < 0 {
		return "", 0, ErrOffNegative
	}
	if len(buf)-off < 4 {
		return "", 0, fmt.Errorf("%w: got %d, want at least %d", ErrNotEnoughBytes, len(buf), 4)
	}

	length := binary.LittleEndian.Uint32(buf[off : off+4])
	if len(buf)-off < 4+int(length) {
		return "", 0, fmt.Errorf("%w: got %d, want at least %d", ErrNotEnoughBytes, len(buf), 4+length)
	}

	raw := buf[off+4 : off+4+int(length)]
	var val []byte
	var err error
	switch enc {
	case TextEncodingWinCyr:
		val, err = winCyr.NewEncoder().Bytes(raw)
	case TextEncodingUTF16:
		val, err = utf16LE.NewDecoder().Bytes(raw)
	}
	if err != nil {
		return "", 0, fmt.Errorf("%w: %w", ErrDecodeFail, err)
	}

	return string(val), 4 + int(length), nil
}
