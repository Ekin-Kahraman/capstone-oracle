package main

import (
	"cmp"
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"golang.org/x/time/rate"

	"github.com/Ekin-Kahraman/capstone/worker/bindings/oracleconsumer"
)

func main() {
	brokers := strings.Split(cmp.Or(os.Getenv("KAFKA_BROKERS"), "localhost:9092"), ",")
	topic := cmp.Or(os.Getenv("KAFKA_TOPIC"), "price-requests")
	if len(os.Args) == 2 && os.Args[1] == "init-topic" {
		if err := prepareTopic(brokers[0], topic); err != nil {
			log.Fatal(err)
		}
		return
	}
	rpc := os.Getenv("RPC_URL")
	address := os.Getenv("CONTRACT_ADDRESS")
	if rpc == "" || !common.IsHexAddress(address) {
		log.Fatal("Set RPC_URL and CONTRACT_ADDRESS for the monitor")
	}
	eth, err := ethclient.Dial(rpc)
	if err != nil {
		log.Fatal("Cannot connect to the Ethereum RPC")
	}
	defer eth.Close()

	contract, err := oracleconsumer.NewOracleconsumer(common.HexToAddress(address), eth)
	if err != nil {
		log.Fatal("Cannot bind OracleConsumer")
	}
	cache := redis.NewClient(&redis.Options{
		Addr:     cmp.Or(os.Getenv("REDIS_ADDR"), "localhost:6379"),
		Password: os.Getenv("REDIS_PASSWORD"),
	})
	defer cache.Close()
	source := observer{
		eth: eth, contract: contract, address: common.HexToAddress(address).Hex(),
		redis: cache,
		kafka: &kafka.Client{Addr: kafka.TCP(brokers...), Timeout: 3 * time.Second},
		topic: topic,
		group: cmp.Or(os.Getenv("KAFKA_GROUP_ID"), "oracle-workers"),
	}
	api := server{
		read:      source.snapshot,
		password:  os.Getenv("DEMO_PASSWORD"),
		workerURL: cmp.Or(os.Getenv("WORKER_URL"), "http://127.0.0.1:8080"),
		requests:  newLimits(),
		// Bound writes across all visitors on this single demo instance.
		submissions: rate.NewLimiter(rate.Every(10*time.Second), 3),
	}
	host := cmp.Or(os.Getenv("LISTEN_HOST"), "127.0.0.1")
	port := cmp.Or(os.Getenv("PORT"), "8090")
	srv := http.Server{
		Addr:        net.JoinHostPort(host, port),
		Handler:     api.routes(),
		ReadTimeout: 5 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second,
	}
	log.Printf("Oracle monitor on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

func timeout(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 12*time.Second)
}
