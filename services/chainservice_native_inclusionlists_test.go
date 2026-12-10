package services

import (
	btypes "github.com/ethpandaops/dora/blockdb/types"
	"github.com/ethpandaops/dora/pqc"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestNativeDependencyUnavailableCannotBeShownAsFrameExemption(t *testing.T) {
	service := new(ChainService)
	outcome := service.buildInclusionListOutcome(&SlotInclusionListsView{}, &SlotInclusionListTarget{}, &btypes.SlotInclusionListEval{}, &btypes.SlotInclusionListTx{Status: btypes.ILTxStatusDependencyUnavailable}, nil)
	require.Equal(t, "unknown", outcome.Group)
	require.Equal(t, "Dependency check unavailable", outcome.Label)
	require.Contains(t, outcome.Reason, "authenticated dependency material")
	require.NotContains(t, outcome.Reason, "exempt")
	old := service.buildInclusionListOutcome(&SlotInclusionListsView{}, &SlotInclusionListTarget{}, nil, &btypes.SlotInclusionListTx{Status: btypes.ILTxStatusFrameTx}, nil)
	require.Equal(t, "not_enforced", old.Group)
	require.Contains(t, old.Reason, "exempt")
}

func TestNativeMemberStatusComparesUnsignedContentsInsteadOfSignatureCount(t *testing.T) {
	lists := &btypes.SlotInclusionLists{Lists: []*btypes.SlotInclusionList{{TxRefs: []uint16{0, 1}}, {TxRefs: []uint16{0, 1}}}}
	indices := []uint32{0, 1}
	require.False(t, inclusionListMemberEquivocated(pqc.NativeProfile, lists, indices))
	require.True(t, inclusionListMemberEquivocated("", lists, indices))
	lists.Lists[1].TxRefs = []uint16{1, 0}
	require.True(t, inclusionListMemberEquivocated(pqc.NativeProfile, lists, indices))
	lists.Lists[1].TxRefs = []uint16{0, 1}
	lists.Lists[1].DependentRoot[0] = 1
	require.False(t, inclusionListMemberEquivocated(pqc.NativeProfile, lists, indices))
}
