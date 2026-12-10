package inclusionlists

import (
	"bytes"
	"encoding/json"
	"math/big"
	"os"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	btypes "github.com/ethpandaops/dora/blockdb/types"
	"github.com/ethpandaops/dora/indexer/beacon"
	"github.com/ethpandaops/dora/pqc"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/spamoor/txtypes"
	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
)

func TestNativeFrameOmissionNeedsDependencyAwareAuthority(t *testing.T) {
	data, err := os.ReadFile("../../../pqc/testdata/dependency8288-independent.json")
	require.NoError(t, err)
	var manifest struct {
		Cases []struct {
			Wire            string
			TransactionHash string `json:"transaction_hash"`
		}
	}
	require.NoError(t, json.Unmarshal(data, &manifest))
	wire := common.FromHex(manifest.Cases[len(manifest.Cases)-1].Wire)
	require.NotEmpty(t, wire)
	branch := phase0.Root{1}
	for _, state := range []string{"omitted", "included", "parent", "late", "malformed"} {
		t.Run(state, func(t *testing.T) {
			raw := wire
			if state == "malformed" {
				raw = []byte{6, 0xff}
			}
			input := &evaluationInput{profile: pqc.NativeProfile, lists: []*beacon.InclusionListObservation{testList(1, 1, branch, 1, raw)}, payload: &all.ExecutionPayload{BaseFeePerGas: uint256.NewInt(1), GasLimit: 30_000_000}, parentTransactions: map[string]bool{}}
			expected := btypes.ILTxStatusDependencyUnavailable
			switch state {
			case "included":
				input.payload.Transactions = []bellatrix.Transaction{wire}
				expected = btypes.ILTxStatusIncluded
			case "parent":
				input.parentTransactions[string(wire)] = true
				expected = btypes.ILTxStatusIncludedEarlier
			case "late":
				input.dueMs = 1
				expected = btypes.ILTxStatusListLate
			case "malformed":
				expected = btypes.ILTxStatusMalformed
			}
			eval := newEvaluation(input)
			require.Equal(t, expected, eval.result.Txs[0].Status)
			require.Empty(t, eval.pending)
			eval.applySenderStates(map[common.Address]*senderState{{}: {nonce: 0, balance: big.NewInt(1_000_000)}})
			require.Equal(t, expected, eval.result.Txs[0].Status)
			if state != "malformed" {
				require.Equal(t, common.HexToHash(manifest.Cases[len(manifest.Cases)-1].TransactionHash), common.Hash(eval.fragment.TxHashes[0]))
			}
			encoded, err := btypes.EncodeSlotMeta(&btypes.SlotMeta{Slot: 100, Bids: []*btypes.SlotMetaBid{}, InclusionLists: eval.fragment})
			require.NoError(t, err)
			decoded, err := btypes.DecodeSlotMeta(encoded)
			require.NoError(t, err)
			require.Equal(t, expected, decoded.InclusionLists.Evals[0].Txs[0].Status)
		})
	}
}

func TestHistoricalFrameExemptionRetainsItsOriginalProfile(t *testing.T) {
	// A historical Frame transfer exercises the existing decoder, with no
	// native schema inference or profile selected from its byte length.
	frame := &txtypes.FrameTx{ChainID: uint256.NewInt(1337), Sender: common.Address{1}, Frames: []*txtypes.Frame{{Mode: 1, Value: uint256.NewInt(0), Limits: txtypes.FrameLimits{Execution: 21000}}}}
	var encoded bytes.Buffer
	require.NoError(t, frame.EncodePayload(&encoded))
	raw := append([]byte{6}, encoded.Bytes()...)
	input := &evaluationInput{lists: []*beacon.InclusionListObservation{testList(1, 1, phase0.Root{}, 1, raw)}, payload: &all.ExecutionPayload{BaseFeePerGas: uint256.NewInt(1)}}
	eval := newEvaluation(input)
	require.Equal(t, btypes.ILTxStatusFrameTx, eval.result.Txs[0].Status)
}

func TestNativeAuthenticationVariantsDoNotInventUnsignedEquivocation(t *testing.T) {
	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	raw := testTx(t, key, 0, 21000, 100, 0)
	branch := phase0.Root{1}
	for _, profile := range []string{pqc.NativeProfile, ""} {
		for _, conflict := range []bool{false, true} {
			first := testList(1, 1, branch, 1, raw)
			second := testList(1, 2, branch, 2, raw)
			if conflict {
				second.InclusionList.Message.Transactions = []bellatrix.Transaction{{2, 3}}
			}
			input := &evaluationInput{profile: profile, lists: []*beacon.InclusionListObservation{first, second}, payload: &all.ExecutionPayload{BaseFeePerGas: uint256.NewInt(1), GasLimit: 30_000_000}}
			eval := newEvaluation(input)
			expectEquivocation := conflict || profile == ""
			for _, flags := range eval.result.ListFlags {
				require.Equal(t, expectEquivocation, flags&btypes.ILListFlagEquivocation != 0)
			}
		}
	}
}

func TestNativeDifferentBranchesHaveIndependentEquivocationScope(t *testing.T) {
	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	raw := testTx(t, key, 0, 21000, 100, 0)
	branch := phase0.Root{1}
	first := testList(1, 1, branch, 1, raw)
	other := testList(1, 2, phase0.Root{2}, 1, raw)
	input := &evaluationInput{profile: pqc.NativeProfile, lists: []*beacon.InclusionListObservation{first, other}, hasDependentRoot: true, dependentRoot: branch, payload: &all.ExecutionPayload{BaseFeePerGas: uint256.NewInt(1), GasLimit: 30_000_000}}
	eval := newEvaluation(input)
	require.Equal(t, []uint8{btypes.ILListFlagEvaluated, btypes.ILListFlagEvaluated | btypes.ILListFlagWrongBranch}, eval.result.ListFlags)
}
