package main

import (
	"context"
	"testing"

	"github.com/nezhahq/agent/model"
	pb "github.com/nezhahq/agent/proto"
)

func TestLeanAgentReportsRemovedTaskTypesDisabled(t *testing.T) {
	removed := []struct {
		name     string
		taskType uint64
	}{
		{name: "exec", taskType: model.TaskTypeExec},
		{name: "fs_list", taskType: model.TaskTypeFsList},
		{name: "fs_read", taskType: model.TaskTypeFsRead},
		{name: "fs_write", taskType: model.TaskTypeFsWrite},
		{name: "fs_delete", taskType: model.TaskTypeFsDelete},
		{name: "fs_transfer", taskType: model.TaskTypeFsTransfer},
		{name: "nat", taskType: model.TaskTypeNAT},
	}
	for _, testCase := range removed {
		t.Run(testCase.name, func(t *testing.T) {
			task := &pb.Task{Id: 7, Type: testCase.taskType}
			result := doTaskWithSnapshot(context.Background(), &model.AgentConfig{}, task)
			if result == nil {
				t.Fatal("removed task type returned no result")
			}
			if result.Successful || result.Data != "task type disabled in lean agent" {
				t.Fatalf("result = %+v, want disabled lean-agent reply", result)
			}
			if result.Id != task.Id || result.Type != task.Type {
				t.Fatalf("result id/type = %d/%d, want %d/%d", result.Id, result.Type, task.Id, task.Type)
			}
		})
	}
}
