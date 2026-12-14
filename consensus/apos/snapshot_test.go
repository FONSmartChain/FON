package apos

import (
	"bytes"
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/params"
)

func TestValidatorSetSort(t *testing.T) {
	size := 100
	validators := make([]common.Address, size)
	for i := 0; i < size; i++ {
		validators[i] = randomAddress()
	}
	sort.Sort(validatorsAscending(validators))
	for i := 0; i < size-1; i++ {
		assert.True(t, bytes.Compare(validators[i][:], validators[i+1][:]) < 0)
	}
}

// TestStoreAndLoadSnapshot checks that a snapshot is written under the snapshot
// key prefix and read back from there.
func TestStoreAndLoadSnapshot(t *testing.T) {
	db := rawdb.NewMemoryDatabase()
	config := &params.APoSConfig{Period: 3, Epoch: 200}

	snap := newSnapshot(config, nil, 400, common.HexToHash("0x02"), []common.Address{randomAddress(), randomAddress()}, nil)
	assert.NoError(t, snap.store(db))
	has, err := db.Has(append([]byte("apos-"), snap.Hash[:]...))
	assert.NoError(t, err)
	assert.True(t, has)
	loaded, err := loadSnapshot(config, nil, db, snap.Hash, nil)
	assert.NoError(t, err)
	assert.Equal(t, snap.Number, loaded.Number)
	assert.Equal(t, snap.Validators, loaded.Validators)

	_, err = loadSnapshot(config, nil, db, common.HexToHash("0x03"), nil)
	assert.Error(t, err)
}
