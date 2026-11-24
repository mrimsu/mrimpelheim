package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"net"
)

const (
	MrimMagic      = 0xdeadbeef
	MrimHeaderSize = 44
)

var (
	MrimEndian = binary.LittleEndian
)

type MrimCommand uint32

type MrimHeader struct {
	Magic    uint32
	Ver      uint32
	Seq      uint32
	Cmd      MrimCommand
	Size     uint32
	Addr     net.IP
	Port     uint32
	Reversed [16]byte
}

func vaildateHeaderBuffer(buf []byte, available int) error {
	if available < 0 {
		return fmt.Errorf("negative available bytes: %d", available)
	}
	if available > len(buf) {
		return fmt.Errorf("available (%d) excceds buffer len (%d)", available, len(buf))
	}
	if available < MrimHeaderSize {
		return fmt.Errorf(
			"not enough bytes for header: got %d, want at least %d",
			available, MrimHeaderSize,
		)
	}
	return nil
}

func DecodeMrimHeader(buf []byte, available int, out *MrimHeader) (int, error) {
	if out == nil {
		return 0, fmt.Errorf("out header not provided")
	}
	if err := vaildateHeaderBuffer(buf, available); err != nil {
		return 0, err
	}

	out.Magic = MrimEndian.Uint32(buf[0:4])
	out.Ver = MrimEndian.Uint32(buf[4:8])
	out.Seq = MrimEndian.Uint32(buf[8:12])
	out.Cmd = MrimCommand(MrimEndian.Uint32(buf[12:16]))
	out.Size = MrimEndian.Uint32(buf[16:20])

	// everything is in little endian, but IPv4 address
	out.Addr = net.IPv4(buf[20], buf[21], buf[22], buf[23])

	out.Port = MrimEndian.Uint32(buf[24:28])
	copy(out.Reversed[:], buf[28:44])

	return MrimHeaderSize, nil
}

func EncodeMrimHeader(head MrimHeader, out *[]byte, available int) (int, error) {
	if out == nil {
		return 0, fmt.Errorf("out buffer not provided")
	}

	buf := *out
	if err := vaildateHeaderBuffer(buf, available); err != nil {
		return 0, err
	}

	MrimEndian.PutUint32(buf[0:4], head.Magic)
	MrimEndian.PutUint32(buf[4:8], head.Ver)
	MrimEndian.PutUint32(buf[8:12], head.Seq)
	MrimEndian.PutUint32(buf[12:16], uint32(head.Cmd))
	MrimEndian.PutUint32(buf[16:20], head.Size)

	ip4 := head.Addr.To4()
	if ip4 == nil {
		clear(buf[20:24])
	} else {
		copy(buf[20:24], ip4)
	}

	MrimEndian.PutUint32(buf[24:28], head.Port)
	copy(buf[28:44], head.Reversed[:])

	return MrimHeaderSize, nil
}

func (h MrimHeader) CloneForResponse(cmd MrimCommand, size uint32, randomize bool) MrimHeader {
	h.Addr = nil
	h.Port = 0

	h.Cmd = cmd
	h.Size = size

	if randomize {
		h.Seq = rand.Uint32()
	}

	return h
}

func ReadMrimPacket(r io.Reader, limit uint32) (MrimHeader, []byte, error) {
	var head MrimHeader
	var buf [MrimHeaderSize]byte
	if _, err := io.ReadFull(r, buf[:]); err != nil {
		return head, nil, err
	}
	if _, err := DecodeMrimHeader(buf[:], len(buf), &head); err != nil {
		return head, nil, fmt.Errorf("decode error: %w", err)
	}
	if head.Magic != MrimMagic {
		return head, nil, fmt.Errorf("invalid magic: 0x%08x", head.Magic)
	}
	if head.Size > limit {
		return head, nil, fmt.Errorf("payload too large: got %d, limit %d", head.Size, limit)
	}
	data := make([]byte, head.Size)
	if _, err := io.ReadFull(r, data); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return head, nil, fmt.Errorf("read error: %w", err)
	}
	return head, data, nil
}
