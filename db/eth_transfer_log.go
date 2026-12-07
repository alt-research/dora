package db

import (
	"fmt"

	"github.com/ethpandaops/dora/dbtypes"
)

// Retain old indexed rows verbatim, but exclude the EIP-7708 emitter from token
// read models. Literal bytes here are a fixed protocol constant, never input.
func ethTransferEmitterSQL() string {
	return EngineQuery(map[dbtypes.DBEngineType]string{
		dbtypes.DBEnginePgsql:  fmt.Sprintf("decode('%s', 'hex')", dbtypes.ETHTransferLogEmitterHex),
		dbtypes.DBEngineSqlite: fmt.Sprintf("X'%s'", dbtypes.ETHTransferLogEmitterHex),
	})
}

func genuineTokenSQL(column string) string {
	return column + " NOT IN (SELECT id FROM el_tokens WHERE contract = " + ethTransferEmitterSQL() + ")"
}
