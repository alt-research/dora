package dbtypes

import "bytes"

// EIP-7708 reuses SYSTEM_ADDRESS as an ETH log emitter. It is not an ERC-20
// contract, even though its Transfer topic and data match that event's ABI.
const ETHTransferLogEmitterHex = "fffffffffffffffffffffffffffffffffffffffe"

func IsETHTransferLogEmitter(address []byte) bool {
	return bytes.Equal(address, []byte{
		0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff,
		0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xfe,
	})
}
