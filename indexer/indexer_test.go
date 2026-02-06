package indexer

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestIndexBlock(t *testing.T) {
	idx := NewIndexer()
	
	block := &Block{
		Height:    1,
		Hash:      "abc123",
		Timestamp: time.Now(),
		TxCount:   5,
	}
	
	idx.IndexBlock(block)
	
	result := idx.GetBlock(1)
	assert.NotNil(t, result)
	assert.Equal(t, "abc123", result.Hash)
	assert.Equal(t, uint64(1), idx.GetLatestHeight())
}

func TestIndexTransaction(t *testing.T) {
	idx := NewIndexer()
	
	tx := &Transaction{
		Hash:    "tx123",
		Height:  1,
		Type:    "transfer",
		Sender:  "cosmos1abc",
		Success: true,
		GasUsed: 50000,
	}
	
	idx.IndexTransaction(tx)
	
	result := idx.GetTransaction("tx123")
	assert.NotNil(t, result)
	assert.Equal(t, "transfer", result.Type)
	
	txs := idx.GetTransactionsByHeight(1)
	assert.Len(t, txs, 1)
}

func TestIndexEvent(t *testing.T) {
	idx := NewIndexer()
	
	event := &Event{
		TxHash: "tx123",
		Type:   "transfer",
		Key:    "recipient",
		Value:  "cosmos1xyz",
		Height: 1,
	}
	
	idx.IndexEvent(event)
	
	events := idx.GetEventsByTx("tx123")
	assert.Len(t, events, 1)
	assert.Equal(t, "recipient", events[0].Key)
	
	eventsByType := idx.GetEventsByType("transfer")
	assert.Len(t, eventsByType, 1)
}

func TestMultipleBlocks(t *testing.T) {
	idx := NewIndexer()
	
	for i := uint64(1); i <= 10; i++ {
		idx.IndexBlock(&Block{Height: i, Hash: "hash"})
	}
	
	assert.Equal(t, 10, idx.GetBlockCount())
	assert.Equal(t, uint64(10), idx.GetLatestHeight())
}

func TestMultipleTransactions(t *testing.T) {
	idx := NewIndexer()
	
	for i := 0; i < 5; i++ {
		idx.IndexTransaction(&Transaction{Hash: string(rune('a' + i)), Height: 1})
	}
	
	assert.Equal(t, 5, idx.GetTxCount())
	txs := idx.GetTransactionsByHeight(1)
	assert.Len(t, txs, 5)
}
