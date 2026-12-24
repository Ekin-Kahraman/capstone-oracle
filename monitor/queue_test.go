package main

import (
	"testing"

	"github.com/segmentio/kafka-go"
)

func TestAssignedWorkers(t *testing.T) {
	group := kafka.DescribeGroupsResponseGroup{Members: []kafka.DescribeGroupsResponseMember{{}}}
	if assignedWorkers(group, "price-requests") != 0 {
		t.Fatal("a worker waiting for a partition cannot handle requests")
	}
	group.Members[0].MemberAssignments.Topics = []kafka.GroupMemberTopic{{Topic: "price-requests", Partitions: []int{0}}}
	if assignedWorkers(group, "price-requests") != 1 || assignedWorkers(group, "other") != 0 {
		t.Fatal("only the assigned topic should report an active worker")
	}
}
