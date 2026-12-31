package main

import (
	"context"
	"io"
	"testing"
	"testing/synctest"

	"github.com/nezhahq/agent/model"
	pb "github.com/nezhahq/agent/proto"
)

func TestSessionRejectsTasksAfterExit(t *testing.T) {
	session := newConnectionSession(context.Background())
	session.signalExit(io.EOF)
	called := false
	execution := agentTaskExecution{session: session, parent: session.requestTaskContext, runTask: func(context.Context, *model.AgentConfig, *pb.Task) *pb.TaskResult { called = true; return nil }}
	execution.dispatch(&pb.Task{Type: model.TaskTypeApplyConfig})
	if called {
		t.Fatal("accepted configuration from exiting session")
	}
}

func TestStreamBudgetsAreIndependentAndReleased(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newConnectionSession(t.Context())
		started := make(chan uint64, 40)
		e := agentTaskExecution{session: s, parent: s.exitContext, runTask: func(ctx context.Context, _ *model.AgentConfig, task *pb.Task) *pb.TaskResult {
			started <- task.Id
			<-ctx.Done()
			return nil
		}}
		// transferSlots caps dashboard-delivered upgrade transfers at 8.
		for id := uint64(1); id <= 9; id++ {
			e.dispatch(&pb.Task{Id: id, Type: model.TaskTypeUpgradeFromDashboard})
		}
		// interactiveSlots caps terminal/FM streams at 16, independently.
		for id := uint64(10); id <= 26; id++ {
			e.dispatch(&pb.Task{Id: id, Type: model.TaskTypeTerminalGRPC})
		}
		synctest.Wait()
		if len(started) != 24 || s.longLivedStreamTasks.activeCount() != 24 {
			t.Errorf("started %d, registered %d", len(started), s.longLivedStreamTasks.activeCount())
		}
		if len(s.transferSlots) != 8 || len(s.interactiveSlots) != 16 {
			t.Errorf("occupied transfer=%d interactive=%d, want 8 and 16", len(s.transferSlots), len(s.interactiveSlots))
		}
		for len(started) > 0 {
			if id := <-started; id == 9 || id == 26 {
				t.Errorf("over-budget stream %d started", id)
			}
		}
		s.stopAndWait(t.Context(), context.Canceled)
		if len(s.transferSlots)+len(s.interactiveSlots) != 0 || s.longLivedStreamTasks.activeCount() != 0 {
			t.Error("stream slot leaked")
		}
	})
}

func TestResultBackpressureStopsOnSessionExit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newConnectionSession(t.Context())
		started := make(chan struct{}, 33)
		e := agentTaskExecution{session: s, parent: s.exitContext, runTask: func(ctx context.Context, _ *model.AgentConfig, _ *pb.Task) *pb.TaskResult {
			started <- struct{}{}
			<-ctx.Done()
			return nil
		}}
		finished := make(chan struct{})
		go func() {
			defer close(finished)
			for range 33 {
				e.dispatch(&pb.Task{Type: model.TaskTypeKeepalive})
			}
		}()
		synctest.Wait()
		if len(started) != 32 {
			t.Errorf("active tasks %d, want 32", len(started))
		}
		select {
		case <-finished:
		default:
			t.Error("receiver blocked behind ordinary work")
		}
		if len(s.pendingResults) != 1 {
			t.Errorf("queued %d tasks, want one", len(s.pendingResults))
		}
		s.signalExit(context.Canceled)
		<-finished
		synctest.Wait()
		if len(s.resultSlots) != 0 || len(started) != 32 || len(s.pendingResults) != 0 || s.pendingResultBytes != 0 {
			t.Errorf("after exit: occupied %d, started %d, pending %d", len(s.resultSlots), len(started), len(s.pendingResults))
		}
	})
}

func TestResultQueueLimitsPreserveControlDispatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newConnectionSession(t.Context())
		defer s.signalExit(context.Canceled)
		release := make(chan struct{})
		started := make(chan uint64, 70)
		busy := make(chan *pb.TaskResult, 10)
		var applied bool
		e := agentTaskExecution{session: s, parent: s.exitContext, runTask: func(ctx context.Context, _ *model.AgentConfig, task *pb.Task) *pb.TaskResult {
			if task.Type == model.TaskTypeServerTransferApply {
				applied = true
				return nil
			}
			started <- task.Id
			select {
			case <-ctx.Done():
			case <-release:
			}
			return nil
		}, send: func(result *pb.TaskResult) error {
			busy <- result
			<-s.exitContext.Done()
			return nil
		}}
		for id := uint64(1); id <= 73; id++ {
			e.dispatch(&pb.Task{Id: id, Type: model.TaskTypeCommand})
		}
		e.dispatch(&pb.Task{Type: model.TaskTypeServerTransferApply})
		synctest.Wait()
		if len(started) != 32 || len(s.pendingResults) != 32 || len(busy) != 8 || !applied || s.exitContext.Err() != nil {
			t.Fatalf("running=%d pending=%d busy=%d control=%t", len(started), len(s.pendingResults), len(busy), applied)
		}
		seen := map[uint64]bool{}
		for len(busy) > 0 {
			r := <-busy
			if r.Successful || r.Data == "" || r.Type != model.TaskTypeCommand || r.Id < 65 || r.Id > 72 || seen[r.Id] {
				t.Fatalf("invalid overload response %v", r)
			}
			seen[r.Id] = true
		}
		close(release)
		synctest.Wait()
		if len(started) != 64 || len(s.resultSlots) != 0 || len(s.pendingResults) != 0 {
			t.Fatalf("after drain: started=%d active=%d pending=%d", len(started), len(s.resultSlots), len(s.pendingResults))
		}
		for len(started) > 0 {
			id := <-started
			if id < 1 || id > 64 || seen[id] {
				t.Fatalf("unexpected or repeated execution %d", id)
			}
			seen[id] = true
		}
		s.signalExit(context.Canceled)
		synctest.Wait()
		if len(s.busyReplies) != 0 {
			t.Error("busy replies retained after exit")
		}
	})
}

func TestResultQueueByteLimitAndExitWithStalledWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newConnectionSession(t.Context())
		s.resultSlots = make(chan struct{}, 4)
		stalled := make(chan struct{})
		defer close(stalled)
		for range cap(s.resultSlots) {
			if !s.submitResultTask(pendingResultTask{run: func() { <-stalled }}) {
				t.Fatal("idle worker rejected task")
			}
		}
		synctest.Wait()
		run := func() { t.Error("queued task started after exit") }
		for range 2 {
			if !s.submitResultTask(pendingResultTask{bytes: 4 << 20, run: run}) {
				t.Fatal("rejected a task within the byte budget")
			}
		}
		if s.submitResultTask(pendingResultTask{bytes: 1, run: run}) {
			t.Error("accepted task beyond the 8 MiB budget")
		}
		s.signalExit(context.Canceled)
		if len(s.pendingResults) != 0 || s.pendingResultBytes != 0 || s.submitResultTask(pendingResultTask{run: run}) {
			t.Error("exiting session retained or admitted queued work while workers were stalled")
		}
	})
}
