package vm

import (
	"encoding/binary"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tendermint/iavl"
	"github.com/tendermint/tendermint/crypto/ed25519"
	"github.com/tendermint/tendermint/crypto/merkle"
	"github.com/tendermint/tendermint/crypto/tmhash"
	dbm "github.com/tendermint/tendermint/libs/db"
	tmtypes "github.com/tendermint/tendermint/types"

	"github.com/ethereum/go-ethereum/core/vm/lightclient"
)

const (
	lightClientTestChainID = "light-client-test"
	lightClientTestStore   = "main"
)

// newTestValidatorSet returns a validator set with deterministic keys, and the
// private keys of its validators by address.
func newTestValidatorSet(seed string, size int) (*tmtypes.ValidatorSet, map[string]ed25519.PrivKeyEd25519) {
	keys := make(map[string]ed25519.PrivKeyEd25519, size)
	validators := make([]*tmtypes.Validator, size)
	for i := range validators {
		key := ed25519.GenPrivKeyFromSecret([]byte(fmt.Sprintf("%s-%d", seed, i)))
		validators[i] = tmtypes.NewValidator(key.PubKey(), 10)
		keys[string(validators[i].Address)] = key
	}
	return tmtypes.NewValidatorSet(validators), keys
}

// newTestHeader returns a header at the given height that is signed by all the
// validators of vals.
func newTestHeader(t *testing.T, height int64, appHash []byte, vals, nextVals *tmtypes.ValidatorSet, keys map[string]ed25519.PrivKeyEd25519) *lightclient.Header {
	header := &tmtypes.Header{
		ChainID:            lightClientTestChainID,
		Height:             height,
		Time:               time.Unix(1700000000+height, 0).UTC(),
		ValidatorsHash:     vals.Hash(),
		NextValidatorsHash: nextVals.Hash(),
		AppHash:            appHash,
	}
	blockID := tmtypes.BlockID{
		Hash:        header.Hash(),
		PartsHeader: tmtypes.PartSetHeader{Total: 1, Hash: tmhash.Sum([]byte("parts"))},
	}
	precommits := make([]*tmtypes.CommitSig, len(vals.Validators))
	for i, validator := range vals.Validators {
		vote := &tmtypes.Vote{
			Type:             tmtypes.PrecommitType,
			Height:           height,
			BlockID:          blockID,
			Timestamp:        header.Time,
			ValidatorAddress: validator.Address,
			ValidatorIndex:   i,
		}
		signature, err := keys[string(validator.Address)].Sign(vote.SignBytes(lightClientTestChainID))
		require.NoError(t, err)
		vote.Signature = signature
		precommits[i] = vote.CommitSig()
	}
	return &lightclient.Header{
		SignedHeader:     tmtypes.SignedHeader{Header: header, Commit: tmtypes.NewCommit(blockID, precommits)},
		ValidatorSet:     vals,
		NextValidatorSet: nextVals,
	}
}

// tmHeaderValidateInput encodes the input of the header validation contract:
// | payload length | consensus state length | consensus state | header |
// | 32 bytes       | 32 bytes               |                 |        |
func tmHeaderValidateInput(t *testing.T, cs lightclient.ConsensusState, header *lightclient.Header) []byte {
	csBytes, err := cs.EncodeConsensusState()
	require.NoError(t, err)
	headerBytes, err := header.EncodeHeader()
	require.NoError(t, err)

	input := make([]byte, 64)
	binary.BigEndian.PutUint64(input[24:32], uint64(32+len(csBytes)+len(headerBytes)))
	binary.BigEndian.PutUint64(input[56:64], uint64(len(csBytes)))
	input = append(input, csBytes...)
	return append(input, headerBytes...)
}

// decodeTmHeaderValidateResult splits the output of the header validation
// contract into the validator-set-changed flag and the new consensus state.
func decodeTmHeaderValidateResult(t *testing.T, result []byte) (bool, lightclient.ConsensusState) {
	require.Greater(t, len(result), 32)
	require.Equal(t, uint64(len(result)-32), binary.BigEndian.Uint64(result[24:32]))
	cs, err := lightclient.DecodeConsensusState(result[32:])
	require.NoError(t, err)
	return result[0] == 0x01, cs
}

func TestTmHeaderValidate(t *testing.T) {
	vals, keys := newTestValidatorSet("validator", 4)
	newVals, _ := newTestValidatorSet("new-validator", 3)

	trusted := lightclient.ConsensusState{
		ChainID:             lightClientTestChainID,
		Height:              1,
		AppHash:             tmhash.Sum([]byte("state-1")),
		CurValidatorSetHash: vals.Hash(),
		NextValidatorSet:    vals,
	}
	contract := &tmHeaderValidate{}

	// The header that directly follows the trusted height, same validators.
	appHash := tmhash.Sum([]byte("state-2"))
	result, err := contract.Run(tmHeaderValidateInput(t, trusted, newTestHeader(t, 2, appHash, vals, vals, keys)))
	require.NoError(t, err)
	changed, cs := decodeTmHeaderValidateResult(t, result)
	assert.False(t, changed)
	assert.Equal(t, lightClientTestChainID, cs.ChainID)
	assert.Equal(t, uint64(2), cs.Height)
	assert.Equal(t, appHash, cs.AppHash)
	assert.Equal(t, vals.Hash(), cs.CurValidatorSetHash)
	assert.Equal(t, vals.Hash(), cs.NextValidatorSet.Hash())

	// A later header that announces a new validator set.
	appHash = tmhash.Sum([]byte("state-10"))
	result, err = contract.Run(tmHeaderValidateInput(t, trusted, newTestHeader(t, 10, appHash, vals, newVals, keys)))
	require.NoError(t, err)
	changed, cs = decodeTmHeaderValidateResult(t, result)
	assert.True(t, changed)
	assert.Equal(t, uint64(10), cs.Height)
	assert.Equal(t, appHash, cs.AppHash)
	assert.Equal(t, vals.Hash(), cs.CurValidatorSetHash)
	assert.Equal(t, newVals.Hash(), cs.NextValidatorSet.Hash())

	// A header of another chain.
	foreign := trusted
	foreign.ChainID = "another-chain"
	_, err = contract.Run(tmHeaderValidateInput(t, foreign, newTestHeader(t, 2, appHash, vals, vals, keys)))
	assert.Error(t, err)

	// A header below the trusted height.
	ahead := trusted
	ahead.Height = 5
	_, err = contract.Run(tmHeaderValidateInput(t, ahead, newTestHeader(t, 2, appHash, vals, vals, keys)))
	assert.Error(t, err)

	// A header signed by validators the consensus state does not trust.
	_, otherKeys := newTestValidatorSet("new-validator", 3)
	_, err = contract.Run(tmHeaderValidateInput(t, trusted, newTestHeader(t, 2, appHash, newVals, newVals, otherKeys)))
	assert.Error(t, err)

	// A header with only one valid signature out of four.
	header := newTestHeader(t, 2, appHash, vals, vals, keys)
	for _, precommit := range header.Commit.Precommits[1:] {
		precommit.Signature[0] ^= 0xff
	}
	_, err = contract.Run(tmHeaderValidateInput(t, trusted, header))
	assert.Error(t, err)

	// Truncated input.
	input := tmHeaderValidateInput(t, trusted, newTestHeader(t, 2, appHash, vals, vals, keys))
	_, err = contract.Run(input[:len(input)-1])
	assert.Error(t, err)

	// The contract is suspended from the Polaris fork on.
	_, err = (&tmHeaderValidatePolaris{}).Run(input)
	assert.EqualError(t, err, "suspend")
}

// newTestStore returns an IAVL store with a few entries, and the multi-store
// proof operator and application hash of a multi-store that contains it.
func newTestStore(t *testing.T) (*iavl.MutableTree, lightclient.MultiStoreProofOp, []byte) {
	tree := iavl.NewMutableTree(dbm.NewMemDB(), 100)
	for i := 0; i < 8; i++ {
		tree.Set([]byte(fmt.Sprintf("key-%d", i)), []byte(fmt.Sprintf("value-%d", i)))
	}
	storeHash, version, err := tree.SaveVersion()
	require.NoError(t, err)

	multiStore := lightclient.NewMultiStoreProofOp([]byte(lightClientTestStore), lightclient.NewMultiStoreProof([]lightclient.StoreInfo{
		{Name: lightClientTestStore, Core: lightclient.StoreCore{CommitID: lightclient.CommitID{Version: version, Hash: storeHash}}},
		{Name: "params", Core: lightclient.StoreCore{CommitID: lightclient.CommitID{Version: version, Hash: tmhash.Sum([]byte("params"))}}},
	}))
	return tree, multiStore, multiStore.Proof.ComputeRootHash()
}

// merkleProofValidateInput encodes the input of the Merkle proof contract:
// | payload length | store name | key length | key | value length | value | app hash | proof |
// | 32 bytes       | 32 bytes   | 32 bytes   |     | 32 bytes     |       | 32 bytes |       |
func merkleProofValidateInput(t *testing.T, storeName string, key, value, appHash []byte, ops ...merkle.ProofOp) []byte {
	proofBytes, err := (&merkle.Proof{Ops: ops}).Marshal()
	require.NoError(t, err)

	length := func(n int) []byte {
		word := make([]byte, 32)
		binary.BigEndian.PutUint64(word[24:], uint64(n))
		return word
	}
	payload := make([]byte, 32)
	copy(payload, storeName)
	payload = append(payload, length(len(key))...)
	payload = append(payload, key...)
	payload = append(payload, length(len(value))...)
	payload = append(payload, value...)
	payload = append(payload, appHash...)
	payload = append(payload, proofBytes...)
	return append(length(len(payload)), payload...)
}

func TestIavlMerkleProofValidate(t *testing.T) {
	tree, multiStore, appHash := newTestStore(t)

	key := []byte("key-3")
	value, proof, err := tree.GetWithProof(key)
	require.NoError(t, err)
	require.Equal(t, []byte("value-3"), value)
	ops := []merkle.ProofOp{iavl.NewIAVLValueOp(key, proof).ProofOp(), multiStore.ProofOp()}

	valid := make([]byte, 32)
	valid[31] = 0x01

	cases := []struct {
		name  string
		input []byte
		ok    bool
	}{
		{"valid proof", merkleProofValidateInput(t, lightClientTestStore, key, value, appHash, ops...), true},
		{"wrong value", merkleProofValidateInput(t, lightClientTestStore, key, []byte("value-4"), appHash, ops...), false},
		{"wrong key", merkleProofValidateInput(t, lightClientTestStore, []byte("key-4"), value, appHash, ops...), false},
		{"wrong store", merkleProofValidateInput(t, "params", key, value, appHash, ops...), false},
		{"wrong app hash", merkleProofValidateInput(t, lightClientTestStore, key, value, tmhash.Sum([]byte("other")), ops...), false},
		{"store proof missing", merkleProofValidateInput(t, lightClientTestStore, key, value, appHash, ops[0]), false},
	}
	for _, c := range cases {
		for name, contract := range map[string]PrecompiledContract{
			"genesis": &iavlMerkleProofValidate{},
			"capella": &iavlMerkleProofValidateCapella{},
		} {
			result, err := contract.Run(c.input)
			if c.ok {
				require.NoError(t, err, "%s (%s)", c.name, name)
				assert.Equal(t, valid, result, "%s (%s)", c.name, name)
			} else {
				assert.EqualError(t, err, "invalid merkle proof", "%s (%s)", c.name, name)
				assert.Nil(t, result, "%s (%s)", c.name, name)
			}
		}
	}

	// Truncated input.
	input := cases[0].input
	_, err = (&iavlMerkleProofValidate{}).Run(input[:len(input)-1])
	assert.Error(t, err)

	// The contract is suspended at the Polaris fork and back with the Capella fork.
	_, err = (&iavlMerkleProofValidatePolaris{}).Run(input)
	assert.EqualError(t, err, "suspend")
}

// TestIavlMerkleProofValidateAbsence checks that a proof of a missing key is
// accepted by the genesis contract and rejected from the Capella fork on.
func TestIavlMerkleProofValidateAbsence(t *testing.T) {
	tree, multiStore, appHash := newTestStore(t)

	key := []byte("key-9")
	value, proof, err := tree.GetWithProof(key)
	require.NoError(t, err)
	require.Nil(t, value)
	input := merkleProofValidateInput(t, lightClientTestStore, key, nil, appHash,
		iavl.NewIAVLAbsenceOp(key, proof).ProofOp(), multiStore.ProofOp())

	result, err := (&iavlMerkleProofValidate{}).Run(input)
	require.NoError(t, err)
	assert.Equal(t, uint8(1), result[len(result)-1])

	result, err = (&iavlMerkleProofValidateCapella{}).Run(input)
	assert.EqualError(t, err, "invalid merkle proof")
	assert.Nil(t, result)
}

// TestCapellaProofVerifiers checks the restrictions on proof operators that
// apply from the Capella fork on.
func TestCapellaProofVerifiers(t *testing.T) {
	tree, _, _ := newTestStore(t)

	key := []byte("key-3")
	_, proof, err := tree.GetWithProof(key)
	require.NoError(t, err)
	require.NotEmpty(t, proof.LeftPath)
	assert.NoError(t, singleValueOpVerifier(iavl.NewIAVLValueOp(key, proof)))
	assert.NoError(t, forbiddenAbsenceOpVerifier(iavl.NewIAVLValueOp(key, proof)))

	// An inner node may carry the hash of one child only.
	forged := *proof
	forged.LeftPath = append(iavl.PathToLeaf{}, proof.LeftPath...)
	forged.LeftPath[0].Left = tmhash.Sum([]byte("left"))
	forged.LeftPath[0].Right = tmhash.Sum([]byte("right"))
	assert.Error(t, singleValueOpVerifier(iavl.NewIAVLValueOp(key, &forged)))

	// A proof over a range of keys is not a proof of a single value.
	_, _, rangeProof, err := tree.GetRangeWithProof([]byte("key-2"), []byte("key-5"), 3)
	require.NoError(t, err)
	assert.Error(t, singleValueOpVerifier(iavl.NewIAVLValueOp([]byte("key-2"), rangeProof)))

	_, absenceProof, err := tree.GetWithProof([]byte("key-9"))
	require.NoError(t, err)
	assert.Error(t, forbiddenAbsenceOpVerifier(iavl.NewIAVLAbsenceOp([]byte("key-9"), absenceProof)))

	assert.Error(t, forbiddenSimpleValueOpVerifier(merkle.SimpleValueOp{}))
}

func TestMultiStore(t *testing.T) {
	goodProof := lightclient.NewMultiStoreProofOp([]byte("legit"), &lightclient.MultiStoreProof{
		StoreInfos: []lightclient.StoreInfo{
			{
				Name: "legit",
				Core: lightclient.StoreCore{
					CommitID: lightclient.CommitID{
						Version: 1,
						Hash:    []byte("legithash"),
					},
				},
			},
		},
	})

	result1, err := goodProof.Run([][]byte{[]byte("legithash")})
	assert.NoError(t, err)

	_, err = goodProof.Run([][]byte{[]byte("evilhash")})
	assert.Error(t, err, "hash mismatch for substore")

	badProof := lightclient.NewMultiStoreProofOp([]byte("legit"), &lightclient.MultiStoreProof{
		StoreInfos: []lightclient.StoreInfo{
			{
				Name: "legit",
				Core: lightclient.StoreCore{
					CommitID: lightclient.CommitID{
						Version: 1,
						Hash:    []byte("evilhash"),
					},
				},
			},
			{
				Name: "legit",
				Core: lightclient.StoreCore{
					CommitID: lightclient.CommitID{
						Version: 1,
						Hash:    []byte("legithash"),
					},
				},
			},
		},
	})

	_, err = badProof.Run([][]byte{[]byte("legithash")})
	assert.Error(t, err, "hash mismatch for substore")

	result2, err := badProof.Run([][]byte{[]byte("evilhash")})
	assert.NoError(t, err)
	assert.Equal(t, result1, result2)

	err = multiStoreOpVerifier(badProof)
	assert.Error(t, err, "duplicated store")
}
