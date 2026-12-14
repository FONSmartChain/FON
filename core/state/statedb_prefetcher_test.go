// Copyright 2026 The FON Smart Chain Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package state

import (
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/rawdb"
	"github.com/ethereum/go-ethereum/core/state/snapshot"
)

// Tests the sequence used when a block is imported: the state root is computed
// once to validate the block and a second time when the state is committed. The
// second computation must not fall back to the account trie that the prefetcher
// loaded for the parent state.
func TestCommitAfterIntermediateRoot(t *testing.T) {
	memdb := rawdb.NewMemoryDatabase()
	db := NewDatabase(memdb)

	// Parent state
	parent, _ := New(common.Hash{}, db, nil)
	for i := byte(1); i < 200; i++ {
		parent.AddBalance(common.BytesToAddress([]byte{i}), big.NewInt(int64(i)))
	}
	parent.IntermediateRoot(false)
	parentRoot, _, err := parent.Commit(nil)
	if err != nil {
		t.Fatalf("failed to commit parent state: %v", err)
	}
	if parentRoot == emptyRoot {
		t.Fatal("parent state is empty")
	}
	if err := db.TrieDB().Commit(parentRoot, false, nil); err != nil {
		t.Fatalf("failed to write parent state: %v", err)
	}
	snaps, err := snapshot.New(memdb, db.TrieDB(), 1, 128, parentRoot, false, true, false, false)
	if err != nil {
		t.Fatalf("failed to create snapshot tree: %v", err)
	}

	// Child state, with a running prefetcher as in block import
	state, err := New(parentRoot, db, snaps)
	if err != nil {
		t.Fatalf("failed to open parent state: %v", err)
	}
	state.StartPrefetcher("test")
	defer state.StopPrefetcher()
	if state.prefetcher == nil {
		t.Fatal("prefetcher was not started")
	}
	prefetcher := state.prefetcher

	for i := byte(1); i < 200; i++ {
		state.AddBalance(common.BytesToAddress([]byte{i}), big.NewInt(1))
	}
	state.Finalise(true)

	// Wait until the prefetcher has opened the parent account trie
	loaded := false
	for i := 0; i < 500 && !loaded; i++ {
		prefetcher.fetchersMutex.RLock()
		_, loaded = prefetcher.fetchers[parentRoot]
		prefetcher.fetchersMutex.RUnlock()
		if !loaded {
			time.Sleep(10 * time.Millisecond)
		}
	}
	if !loaded {
		t.Fatal("prefetcher did not load the parent account trie")
	}

	want := state.IntermediateRoot(true)
	if want == parentRoot {
		t.Fatal("state root did not change")
	}
	if state.prefetcher != nil {
		t.Error("prefetcher is still attached after the state root was computed")
	}
	if got := state.StateIntermediateRoot(); got != want {
		t.Errorf("state root changed on recomputation: got %x, want %x", got, want)
	}

	state.SetExpectedStateRoot(want)
	state.MarkFullProcessed()
	got, _, err := state.Commit(nil)
	if err != nil {
		t.Fatalf("commit failed: %v", err)
	}
	if got != want {
		t.Errorf("committed root mismatch: got %x, want %x", got, want)
	}
}
