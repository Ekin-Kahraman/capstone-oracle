package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"time"

	"github.com/segmentio/kafka-go"
)

type queueState struct {
	Topic     string `json:"topic"`
	Group     string `json:"group"`
	Workers   int    `json:"workers"`
	End       int64  `json:"end"`
	Committed int64  `json:"committed"`
	Jobs      []job  `json:"jobs"`
}

type job struct {
	ID        string `json:"id"`
	Pair      string `json:"pair"`
	Offset    int64  `json:"offset"`
	Timestamp int64  `json:"timestamp"`
}

// The demo topic has one partition. Read it directly without joining the
// worker group, taking its jobs or committing any offsets.
func (o *observer) queue(ctx context.Context) (queueState, error) {
	q := queueState{Topic: o.topic, Group: o.group, Jobs: []job{}}
	offsets, err := o.kafka.ListOffsets(ctx, &kafka.ListOffsetsRequest{
		Topics: map[string][]kafka.OffsetRequest{o.topic: {kafka.FirstOffsetOf(0), kafka.LastOffsetOf(0)}},
	})
	if err != nil || len(offsets.Topics[o.topic]) != 1 || offsets.Topics[o.topic][0].Error != nil {
		return q, errors.New("topic offsets unavailable")
	}
	partition := offsets.Topics[o.topic][0]
	q.End = partition.LastOffset
	group, err := o.kafka.DescribeGroups(ctx, &kafka.DescribeGroupsRequest{GroupIDs: []string{o.group}})
	if err != nil || len(group.Groups) != 1 || group.Groups[0].Error != nil {
		return q, errors.New("consumer group unavailable")
	}
	q.Workers = assignedWorkers(group.Groups[0], o.topic)
	committed, err := o.kafka.OffsetFetch(ctx, &kafka.OffsetFetchRequest{
		GroupID: o.group, Topics: map[string][]int{o.topic: {0}},
	})
	if err != nil || committed.Error != nil || len(committed.Topics[o.topic]) != 1 || committed.Topics[o.topic][0].Error != nil {
		return q, errors.New("consumer offset unavailable")
	}
	q.Committed = max(0, committed.Topics[o.topic][0].CommittedOffset)
	start := max(partition.FirstOffset, q.End-20)
	if start >= q.End {
		return q, nil
	}

	result, err := o.kafka.Fetch(ctx, &kafka.FetchRequest{
		Topic: o.topic, Partition: 0, Offset: start, MaxWait: time.Second, MaxBytes: 1024 * 1024,
	})
	if err != nil || result.Error != nil {
		return q, errors.New("topic unavailable")
	}
	if closer, ok := result.Records.(io.Closer); ok {
		defer closer.Close()
	}
	for {
		record, err := result.Records.ReadRecord()
		if err == io.EOF {
			break
		}
		if err != nil {
			return q, err
		}
		if record.Offset < start || record.Offset >= q.End || record.Value == nil {
			continue
		}
		var j job
		if json.NewDecoder(io.LimitReader(record.Value, 4096)).Decode(&j) != nil || !slices.Contains(pairs, j.Pair) {
			continue
		}
		j.Timestamp = record.Time.Unix()
		j.Offset = record.Offset
		q.Jobs = append(q.Jobs, j)
	}
	slices.Reverse(q.Jobs)
	return q, nil
}

// A member can join the group before it has any work assigned to it.
func assignedWorkers(group kafka.DescribeGroupsResponseGroup, topic string) int {
	workers := 0
	for _, member := range group.Members {
		for _, assignment := range member.MemberAssignments.Topics {
			if assignment.Topic == topic && slices.Contains(assignment.Partitions, 0) {
				workers++
				break
			}
		}
	}
	return workers
}
