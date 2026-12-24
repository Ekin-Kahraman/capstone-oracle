package main

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"

	"github.com/Ekin-Kahraman/capstone/worker/bindings/oracleconsumer"
)

var pairs = []string{"ETH/USD", "BTC/USD", "SOL/USD"}

type observer struct {
	eth          *ethclient.Client
	contract     *oracleconsumer.Oracleconsumer
	address      string
	redis        *redis.Client
	kafka        *kafka.Client
	topic, group string
}

type snapshot struct {
	Updated  int64      `json:"updated"`
	ChainID  uint64     `json:"chainId"`
	Block    uint64     `json:"block"`
	Contract string     `json:"contract"`
	Prices   []price    `json:"prices"`
	Events   []event    `json:"events"`
	Queue    queueState `json:"queue"`
	Writable bool       `json:"writable"`
}

type price struct {
	Pair         string `json:"pair"`
	Value        string `json:"value"`
	Timestamp    int64  `json:"timestamp"`
	Count        uint64 `json:"count"`
	CacheSeconds int    `json:"cacheSeconds"`
}

type event struct {
	Pair      string `json:"pair"`
	Value     string `json:"value"`
	Timestamp int64  `json:"timestamp"`
	Block     uint64 `json:"block"`
	Tx        string `json:"tx"`
	Submitter string `json:"submitter"`
}

// Only publish a snapshot if all sources responded. The UI keeps the last good one.
func (o *observer) snapshot(ctx context.Context) (snapshot, error) {
	var s snapshot
	q, err := o.queue(ctx)
	if err != nil {
		return s, errors.New("Kafka unavailable")
	}
	s.Queue = q
	id, err := o.eth.ChainID(ctx)
	if err != nil || !id.IsUint64() || (id.Uint64() != 31337 && id.Uint64() != 11155111) {
		return s, errors.New("Expected Anvil or Sepolia")
	}
	head, err := o.eth.HeaderByNumber(ctx, nil)
	if err != nil {
		return s, errors.New("Chain unavailable")
	}
	s.ChainID = id.Uint64()
	s.Block = head.Number.Uint64()
	s.Contract = o.address
	// Read every price at the same block, even when a transaction arrives mid-request.
	opts := &bind.CallOpts{Context: ctx, BlockNumber: head.Number}
	for _, pair := range pairs {
		value, ts, err := o.contract.GetLatestPrice(opts, pair)
		if err != nil {
			return s, errors.New("Contract unavailable")
		}
		count, err := o.contract.GetHistoryLength(opts, pair)
		if err != nil {
			return s, errors.New("History unavailable")
		}
		ttl, err := o.redis.TTL(ctx, "price:"+pair).Result()
		if err != nil {
			return s, errors.New("Redis unavailable")
		}
		s.Prices = append(s.Prices, price{pair, value.String(), ts.Int64(), count.Uint64(), max(0, int(ttl.Seconds()))})
	}
	events, err := o.events(ctx, s.Block, s.ChainID)
	if err != nil {
		return s, errors.New("Contract events unavailable")
	}
	s.Events = events
	s.Updated = time.Now().Unix()
	return s, nil
}

func (o *observer) events(ctx context.Context, head, chainID uint64) ([]event, error) {
	// Keep the Sepolia log query inside the free RPC block range.
	limit := uint64(500)
	if chainID == 11155111 {
		limit = 10
	}
	start := head + 1 - min(limit, head+1)
	iter, err := o.contract.FilterPriceSubmitted(&bind.FilterOpts{Start: start, End: &head, Context: ctx}, nil, nil)
	if err != nil {
		return nil, err
	}
	defer iter.Close()
	events := []event{}
	for iter.Next() {
		e := iter.Event
		// Indexed Solidity strings appear as hashes in event logs.
		for _, pair := range pairs {
			if crypto.Keccak256Hash([]byte(pair)) == e.Pair {
				events = append(events, event{pair, e.Price.String(), e.Timestamp.Int64(), e.Raw.BlockNumber, e.Raw.TxHash.Hex(), e.Submitter.Hex()})
				break
			}
		}
	}
	slices.Reverse(events)
	return events[:min(20, len(events))], iter.Error()
}
