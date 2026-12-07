package handlers

import (
	"bytes"
	"testing"
	"time"

	"github.com/ethpandaops/dora/cache"
	"github.com/ethpandaops/dora/types"
	"github.com/ethpandaops/dora/types/models"
	"github.com/ethpandaops/dora/utils"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func TestValidatorCachePreservesActualXMSSAndBLSKeyLengths(t *testing.T) {
	old := utils.Config
	utils.Config = &types.Config{}
	defer func() { utils.Config = old }()
	for _, size := range []int{32, 48} {
		store, err := cache.NewTieredCache(1, "", "test", logrus.New())
		require.NoError(t, err)
		key := bytes.Repeat([]byte{0xc7}, size)
		in := &models.ValidatorsPageData{Validators: []*models.ValidatorsPageDataValidator{{PublicKey: key}}}
		require.NoError(t, store.Set("validators:keys", in, time.Hour))
		out := &models.ValidatorsPageData{}
		_, err = store.Get("validators:keys", out)
		require.NoError(t, err)
		require.Equal(t, key, out.Validators[0].PublicKey, "cache must not pad or truncate the consensus key")
	}
}
