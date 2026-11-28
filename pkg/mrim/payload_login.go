package mrim

import (
	"encoding/binary"
	"fmt"
)

type UserStatus uint32

type LoginPayload struct {
	Login    string
	Password string
	Status   UserStatus
	UA       string
}

const (
	StatusOffline        UserStatus = 0x00000000
	StatusOnline         UserStatus = 0x00000001
	StatusAway           UserStatus = 0x00000002
	StatusUndeterminated UserStatus = 0x00000003
	StatusInvisible      UserStatus = 0x80000001
)

func DecodeLoginPayload(buf []byte, off int, out *LoginPayload) (int, error) {
	if out == nil {
		return 0, ErrOutNil
	}
	if off < 0 {
		return 0, ErrOffNegative
	}
	if len(buf)-off < HeaderSize {
		return 0, fmt.Errorf("%w: got %d, want %d", ErrNotEnoughBytes, len(buf), HeaderSize)
	}

	login, read, err := DecodeString(buf, off, TextEncodingWinCyr)
	if err != nil {
		return read, err
	}
	out.Login = login

	password, n, err := DecodeString(buf, off+read, TextEncodingWinCyr)
	read += n
	if err != nil {
		return read, err
	}
	out.Password = password

	out.Status = UserStatus(binary.LittleEndian.Uint32(buf[off+read : off+read+4]))
	read += 4

	ua, n, err := DecodeString(buf, off+read, TextEncodingWinCyr)
	read += n
	if err != nil {
		return read, err
	}
	out.UA = ua

	return read, err
}

// TODO: EncodeLoginPayload
