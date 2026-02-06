package indexer

import (
	"sync"
	"time"
)

type Block struct {
	Height    uint64
	Hash      string
	Timestamp time.Time
	TxCount   int
}

type Transaction struct {
	Hash      string
	Height    uint64
	Type      string
	Sender    string
	Success   bool
	GasUsed   uint64
	Timestamp time.Time
}

type Event struct {
	TxHash   string
	Type     string
	Key      string
	Value    string
	Height   uint64
}

type Indexer struct {
	mu           sync.RWMutex
	blocks       map[uint64]*Block
	txs          map[string]*Transaction
	txsByHeight  map[uint64][]*Transaction
	events       map[string][]*Event
	eventsByType map[string][]*Event
	latestHeight uint64
}

func NewIndexer() *Indexer {
	return &Indexer{
		blocks:       make(map[uint64]*Block),
		txs:          make(map[string]*Transaction),
		txsByHeight:  make(map[uint64][]*Transaction),
		events:       make(map[string][]*Event),
		eventsByType: make(map[string][]*Event),
	}
}

func (idx *Indexer) IndexBlock(block *Block) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.blocks[block.Height] = block
	if block.Height > idx.latestHeight {
		idx.latestHeight = block.Height
	}
}

func (idx *Indexer) IndexTransaction(tx *Transaction) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.txs[tx.Hash] = tx
	idx.txsByHeight[tx.Height] = append(idx.txsByHeight[tx.Height], tx)
}

func (idx *Indexer) IndexEvent(event *Event) {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	idx.events[event.TxHash] = append(idx.events[event.TxHash], event)
	idx.eventsByType[event.Type] = append(idx.eventsByType[event.Type], event)
}

func (idx *Indexer) GetBlock(height uint64) *Block {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.blocks[height]
}

func (idx *Indexer) GetTransaction(hash string) *Transaction {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.txs[hash]
}

func (idx *Indexer) GetTransactionsByHeight(height uint64) []*Transaction {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.txsByHeight[height]
}

func (idx *Indexer) GetEventsByTx(txHash string) []*Event {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.events[txHash]
}

func (idx *Indexer) GetEventsByType(eventType string) []*Event {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.eventsByType[eventType]
}

func (idx *Indexer) GetLatestHeight() uint64 {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return idx.latestHeight
}

func (idx *Indexer) GetBlockCount() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.blocks)
}

func (idx *Indexer) GetTxCount() int {
	idx.mu.RLock()
	defer idx.mu.RUnlock()
	return len(idx.txs)
}
