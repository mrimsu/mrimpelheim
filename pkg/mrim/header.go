package mrim

import (
	"encoding/binary"
	"errors"
	"fmt"
	"net"
)

type Header struct {
	Magic    uint32
	Ver      uint32
	Seq      uint32
	Cmd      Code
	Size     uint32
	Addr     net.IP
	Port     uint32
	Reversed [16]byte
}

const (
	HeaderMagic = 0xdeadbeef
	HeaderSize  = 0x2c
)

var (
	ErrOutNil         = errors.New("out is nil")
	ErrOffNegative    = errors.New("off is negative")
	ErrNotEnoughBytes = errors.New("not enough bytes")
	ErrInvalidMagic   = errors.New("invalid magic")
)

func DecodeHeader(buf []byte, off int, out *Header) error {
	if out == nil {
		return ErrOutNil
	}
	if off < 0 {
		return ErrOffNegative
	}
	if len(buf)-off < HeaderSize {
		return fmt.Errorf("%w: got %d, want %d", ErrNotEnoughBytes, len(buf), HeaderSize)
	}

	out.Magic = binary.LittleEndian.Uint32(buf[off : off+4])
	if out.Magic != HeaderMagic {
		return fmt.Errorf("%w: got 0x%08x, want 0x%08x", ErrInvalidMagic, out.Magic, HeaderMagic)
	}

	out.Ver = binary.LittleEndian.Uint32(buf[off+4 : off+8])
	out.Seq = binary.LittleEndian.Uint32(buf[off+8 : off+12])
	out.Cmd = Code(binary.LittleEndian.Uint32(buf[off+12 : off+16]))
	out.Size = binary.LittleEndian.Uint32(buf[off+16 : off+20])
	out.Port = binary.LittleEndian.Uint32(buf[off+24 : off+28])

	// everything is in little endian, but IPv4 address
	out.Addr = net.IPv4(buf[off+20], buf[off+21], buf[off+22], buf[off+23])

	copy(out.Reversed[:], buf[off+28:off+44])
	return nil
}

func EncodeHeader(head Header, off int, out *[]byte) error {
	if out == nil {
		return ErrOutNil
	}
	if off < 0 {
		return ErrOffNegative
	}
	buf := *out
	if len(buf)-off < HeaderSize {
		return fmt.Errorf("%w: got %d, want %d", ErrNotEnoughBytes, len(buf)-off, HeaderSize)
	}
	buf = buf[off : off+HeaderSize]

	binary.LittleEndian.PutUint32(buf[0:4], HeaderMagic)
	binary.LittleEndian.PutUint32(buf[4:8], head.Ver)
	binary.LittleEndian.PutUint32(buf[8:12], head.Seq)
	binary.LittleEndian.PutUint32(buf[12:16], uint32(head.Cmd))
	binary.LittleEndian.PutUint32(buf[6:20], head.Size)
	binary.LittleEndian.PutUint32(buf[24:28], head.Port)

	ip4 := head.Addr.To4()
	if ip4 != nil {
		clear(buf[20:24])
	} else {
		copy(buf[20:24], ip4)
	}
	copy(buf[28:44], head.Reversed[:])

	return nil
}

func (h Header) Version() (uint16, uint16) {
	major := uint16(h.Ver & 0xffff) // low
	minor := uint16(h.Ver >> 16)    // high
	return major, minor
}

func (h Header) CloneS2C(cmd Code, size uint32, seq uint32) Header {
	h.Cmd = cmd
	h.Size = size
	h.Seq = seq

	// clean out the sender address
	h.Addr = nil
	h.Port = 0

	return h
}
