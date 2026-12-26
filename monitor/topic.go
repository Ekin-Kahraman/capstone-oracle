package main

import (
	"context"
	"errors"
	"time"

	"github.com/segmentio/kafka-go"
)

// The hosted demo uses a single broker, like the local Compose project.
func prepareTopic(address, topic string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()
	for ctx.Err() == nil {
		conn, err := kafka.DialContext(ctx, "tcp", address)
		if err == nil {
			conn.SetDeadline(time.Now().Add(4 * time.Second))
			err = conn.CreateTopics(kafka.TopicConfig{Topic: topic, NumPartitions: 1, ReplicationFactor: 1})
			conn.Close()
			if err == nil || errors.Is(err, kafka.TopicAlreadyExists) {
				leader, err := kafka.DialLeader(ctx, "tcp", address, topic, 0)
				if err == nil {
					leader.Close()
					return nil
				}
			}
		}
		time.Sleep(time.Second)
	}
	return errors.New("Kafka topic did not become ready")
}
