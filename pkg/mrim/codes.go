package mrim

type Code uint32

const (
	C2SHello    = 0x1001
	S2CHelloAck = 0x1002
	C2SPing     = 0x1006
	// Authentication
	C2SLogin2   = 0x1038
	S2CLoginAck = 0x1004
	S2CLoginRej = 0x1005
)
