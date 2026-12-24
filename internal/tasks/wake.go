package tasks

import (
	"context"
	"fmt"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
)

// wake hands a task's firing to the work it wakes. The task has no run of its
// own then, so it has no result either: nothing is delivered or checked here.
func (r *Runtime) wake(ctx context.Context, task taskRow, agentID string, meta execMeta) any {
	name := orString(task.Name, fmt.Sprintf("Task %d", task.ID))
	entry := lifecycle{userID: task.UserID, taskID: task.ID, name: name, agentID: agentID, kind: "task_completed", meta: meta}
	err := r.cfg.Waker.WakeForTask(ctx, WakeRequest{
		UserID: task.UserID, Wakes: task.Wakes.String, TaskID: task.ID, Name: name,
		Prompt:      jsv.Trim(jsv.Text(asObject(task.TaskConfig).Val("prompt"))),
		TriggerType: meta.triggerType, Trigger: r.summarizeTrigger(meta.triggerType, asObject(task.TriggerConfig)),
		Event: triggerEventText(meta.triggerPayload), FiredAt: meta.scheduledAt,
	})
	if err != nil {
		r.log.Error("waking the task's conversation failed", "task", task.ID, "error", err)
		entry.kind, entry.err = "task_failed", err.Error()
		r.record(ctx, entry)
		r.emit(task.UserID, "tasks:task_skipped", jsv.NewObject().Set("taskId", float64(task.ID)).
			Set("reason", "execution_failed").Set("error", err.Error()).Set("timestamp", jsv.ISO(r.now())))
		return jsv.NewObject().Set("error", err.Error())
	}
	r.record(ctx, entry)
	r.emit(task.UserID, "tasks:task_complete", jsv.NewObject().Set("taskId", float64(task.ID)).Set("result", nil))
	return nil
}
