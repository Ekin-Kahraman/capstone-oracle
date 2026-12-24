package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"github.com/Ekin-Kahraman/capstone/worker/internal/cache"
	"github.com/Ekin-Kahraman/capstone/worker/internal/chain"
	"github.com/Ekin-Kahraman/capstone/worker/internal/client"
	"github.com/Ekin-Kahraman/capstone/worker/internal/queue"
)

type Worker struct {
	cache  *cache.PriceCache
	oracle *client.OracleClient
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	rpcURL := os.Getenv("RPC_URL")
	contractAddr := cmp.Or(os.Getenv("CONTRACT_ADDRESS"), os.Getenv("ORACLE_CONSUMER_ADDRESS"))
	privateKey := strings.TrimPrefix(os.Getenv("PRIVATE_KEY"), "0x")
	if rpcURL == "" || !common.IsHexAddress(contractAddr) || privateKey == "" {
		return errors.New("set RPC_URL, a valid CONTRACT_ADDRESS or ORACLE_CONSUMER_ADDRESS, and PRIVATE_KEY")
	}

	chainClient, err := chain.NewClient(ctx, rpcURL, contractAddr, privateKey)
	if err != nil {
		return fmt.Errorf("create chain client: %w", err)
	}

	redisAddr := cmp.Or(os.Getenv("REDIS_ADDR"), "localhost:6379")
	priceCache := cache.NewPriceCache(redisAddr, time.Minute)
	w := &Worker{
		cache:  priceCache,
		oracle: client.NewOracleClientWithCache(chainClient, priceCache),
	}

	brokers := strings.Split(cmp.Or(os.Getenv("KAFKA_BROKERS"), "localhost:9092"), ",")
	for i := range brokers {
		brokers[i] = strings.TrimSpace(brokers[i])
	}
	topic := cmp.Or(os.Getenv("KAFKA_TOPIC"), "price-requests")
	groupID := cmp.Or(os.Getenv("KAFKA_GROUP_ID"), "oracle-workers")
	consumer := queue.NewConsumer(brokers, topic, groupID)
	defer consumer.Close()
	producer := queue.NewProducer(brokers, topic)
	defer producer.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	api := &apiServer{publish: producer.Publish}
	server := &http.Server{
		Addr:         ":8080",
		Handler:      api.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
		cancel()
	}()

	log.Printf("consuming jobs with simulated prices: topic=%s group=%s", topic, groupID)
	err = consumer.Consume(ctx, w.processJob)

	shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil {
		_ = server.Close()
		return shutdownErr
	}
	if serveErr := <-serverErr; !errors.Is(serveErr, http.ErrServerClosed) {
		return serveErr
	}
	return err
}

func (w *Worker) processJob(ctx context.Context, job queue.Job) error {
	// Check cache
	_, ts, hit, _ := w.cache.Get(ctx, job.Pair)
	if hit && time.Now().Unix()-int64(ts) < 60 {
		// Cached, recent — skip
		return nil
	}

	// Simulate fetching price (or call real source)
	fetched := simulatePrice(job.Pair)
	if fetched == 0 {
		return fmt.Errorf("no simulated price for %q", job.Pair)
	}
	priceWei := big.NewInt(int64(fetched * 1e8))

	// Submit on chain
	txHash, err := w.oracle.SubmitWithRetry(ctx, client.PriceUpdate{
		Pair:  job.Pair,
		Price: priceWei,
	})
	if err != nil {
		return err
	}

	// Update cache
	_ = w.cache.Set(ctx, job.Pair, priceWei, uint64(time.Now().Unix()))

	log.Printf("submitted: pair=%s tx=%s", job.Pair, txHash)
	return nil
}

func simulatePrice(pair string) float64 {
	switch pair {
	case "ETH/USD":
		return 3500
	case "BTC/USD":
		return 90000
	case "SOL/USD":
		return 150
	default:
		return 0
	}
}
