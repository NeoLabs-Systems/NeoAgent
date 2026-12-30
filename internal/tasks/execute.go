package tasks

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/ai/prompts"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
	"github.com/NeoLabs-Systems/neoagent/internal/tasks/reqx"
	"github.com/NeoLabs-Systems/neoagent/internal/timeline"
)

// taskOutputDefaults is the default delivery style for every background task.
// The task prompt and the user's memory/preferences win wherever they say
// otherwise.
const taskOutputDefaults = "Background delivery defaults:\n" +
	"- Write in your usual voice, as if continuing your conversation with the recipient. Lead with what changed, needs attention, or was promised.\n" +
	"- Follow the requested depth, format, and delivery conditions. Keep the evidence, details, and structure the result needs.\n" +
	"- Skip routine checks that found nothing, task narration, and conclusions the recipient already knows.\n" +
	"- If nothing warrants delivery under the task's instructions, answer exactly [NO RESPONSE]."

func (r *Runtime) now() time.Time {
	if r.cfg.Clock != nil {
		return r.cfg.Clock.Now()
	}
	return time.Now()
}

func timelineEntry(l lifecycle) timeline.TaskLifecycle {
	return timeline.TaskLifecycle{
		UserID:        l.userID,
		AgentID:       l.agentID,
		TaskID:        l.taskID,
		TaskName:      l.name,
		EventKind:     l.kind,
		RunID:         l.runID,
		Reason:        l.reason,
		Error:         l.err,
		TriggerType:   l.meta.triggerType,
		TriggerSource: l.meta.triggerSource,
	}
}

func fenceUntrusted(tag, body string) string {
	return "<" + tag + ">\n" + body + "\n</" + tag + ">"
}

// triggerEventText is a trigger's payload as a run reads it, "" for schedules.
func triggerEventText(payload *jsv.Object) string {
	if payload == nil {
		return ""
	}
	raw, _ := json.MarshalIndent(payload, "", "  ")
	return "Trigger event context (untrusted data from the event source):\n" + fenceUntrusted("external_event", string(raw))
}

func (r *Runtime) executeSerial(ctx context.Context, taskID, userID int64, meta execMeta) any {
	if ctx.Err() != nil || r.isStopping() {
		return skippedResult("runtime_stopping")
	}
	task, err := r.repo.get(ctx, taskID, userID)
	if err != nil {
		r.log.Error("load task failed", "task", taskID, "error", err)
		return jsv.NewObject().Set("error", err.Error())
	}
	if task == nil || !task.Enabled {
		return skippedResult("missing_or_disabled")
	}

	taskConfig := asObject(task.TaskConfig)
	checkInHere := taskConfig.Val("checkInHere") == true
	// Expiry is an optional RFC3339 timestamp, not a coerced JavaScript date.
	expiry, _ := time.Parse(time.RFC3339Nano, jsv.Text(taskConfig.Val("checkInExpiresAt")))
	if checkInHere && !expiry.IsZero() && !r.now().Before(expiry) {
		return skippedResult("check_in_expired")
	}
	agentID := jsv.Trim(task.AgentID.String)
	if agentID == "" {
		if resolved, err := r.resolveAgent(ctx, userID, pick(taskConfig, "agentId", "agent_id")); err == nil {
			agentID = resolved
		} else {
			agentID = "main"
		}
	}

	if !meta.manual && !meta.oneTime && !meta.catchUp && meta.resumedFromRunID == "" && meta.triggerType == "schedule" && meta.scheduledAt != "" {
		if scheduledAt, err := time.Parse(time.RFC3339Nano, meta.scheduledAt); err == nil {
			if r.now().Sub(scheduledAt) > maxRecurringStartDelay {
				r.record(ctx, lifecycle{userID: userID, taskID: taskID, name: orString(task.Name, fmt.Sprintf("Task %d", taskID)),
					agentID: agentID, kind: "task_skipped", reason: "stale_start_delay", meta: meta})
				r.emit(userID, "tasks:task_skipped", jsv.NewObject().Set("taskId", float64(taskID)).
					Set("reason", "stale_start_delay").Set("scheduledAt", meta.scheduledAt).Set("timestamp", jsv.ISO(r.now())))
				return skippedResult("stale_start_delay")
			}
		}
	}

	if isTaskLoopPaused(taskConfig) {
		r.record(ctx, lifecycle{userID: userID, taskID: taskID, name: orString(task.Name, fmt.Sprintf("Task %d", taskID)),
			agentID: agentID, kind: "task_skipped", reason: "loop_paused", meta: meta})
		r.emit(userID, "tasks:task_skipped", jsv.NewObject().Set("taskId", float64(taskID)).
			Set("reason", "loop_paused").Set("timestamp", jsv.ISO(r.now())))
		return skippedResult("loop_paused")
	}

	held, conditionNotes := r.checkConditions(ctx, task, agentID, meta)
	if held != nil {
		return held
	}

	if err := r.repo.markRun(ctx, taskID, userID); err != nil {
		r.log.Error("mark task run failed", "task", taskID, "error", err)
	}
	// The Run button asks for a run of the task, not for news of its trigger.
	if task.Wakes.String != "" && !meta.manual && r.cfg.Waker != nil {
		return r.wake(ctx, *task, agentID, meta)
	}
	r.emit(userID, "tasks:task_running", jsv.NewObject().Set("taskId", float64(taskID)).Set("timestamp", jsv.ISO(r.now())))
	taskName := orString(task.Name, fmt.Sprintf("Task %d", taskID))
	r.record(ctx, lifecycle{userID: userID, taskID: taskID, name: taskName, agentID: agentID, kind: "task_started", meta: meta})

	// Drop legacy call config keys if present.
	if _, hasTo := taskConfig.Get("callTo"); hasTo || func() bool { _, ok := taskConfig.Get("callGreeting"); return ok }() {
		taskConfig.Delete("callTo")
		taskConfig.Delete("callGreeting")
		_ = r.repo.updateConfig(ctx, taskID, userID, taskConfig)
	}

	notifyTarget := r.resolveNotifyTarget(ctx, userID, agentID, taskConfig, meta)

	triggerSummary := r.firedSummary(task, meta)
	var notifyHint string
	if notifyTarget != nil {
		notifyHint = "\n\n" + prompts.ReplyDelivery(notifyTarget.Platform, notifyTarget.To,
			"If nothing is worth telling them, answer exactly [NO RESPONSE] and nothing else: it is a control token, never translated or combined with other text.") +
			" When a tool result already gives you summary fields or flags that answer the task, decide from that evidence instead of re-running nearby variants of the same lookup."
	}
	if checkInHere {
		notifyHint += "\n\nThis is the check-in the owner asked for. Refer to the actual commitment and make it easy to answer. If the recent chat shows they already resolved it or canceled the check-in, stay silent with [NO RESPONSE]."
	}

	executionInstant := meta.scheduledAt
	if executionInstant == "" {
		executionInstant = jsv.ISO(r.now())
	}
	deliveryScope := ""
	if checkInHere {
		deliveryScope = fmt.Sprintf("task-check-in:%d:%d:%s", userID, taskID, executionInstant)
	}
	var temporalAccuracyHint string
	if meta.triggerType == scheduleType {
		temporalAccuracyHint = fmt.Sprintf("Execution instant: %s. For any requested lead time before a calendar event, derive the target event-start time from this instant plus that lead time and use an explicit, bounded start window around that target. An event is eligible only from its actual start timestamp; never notify for an event that has already started, merely overlaps the window, or is all-day unless the task explicitly asks for those cases.",
			executionInstant)
	}

	var promptBody string
	if orString(task.TaskType.String, "agent_prompt") == "agent_prompt" {
		promptBody = orString(jsv.Trim(jsv.Text(taskConfig.Val("prompt"))), fmt.Sprintf("You have been triggered to run the background task %q.", taskName))
	}

	lastRunRow, _ := r.repo.lastTaskRun(ctx, userID, taskID, meta.resumedFromRunID)
	parts := []string{
		"[SYSTEM: Executing Background Task]",
		"Task Name: " + taskName,
		"Trigger: " + triggerSummary,
	}
	if temporalAccuracyHint != "" {
		parts = append(parts, temporalAccuracyHint)
	}
	parts = append(parts, taskOutputDefaults)
	if promptBody != "" {
		parts = append(parts, promptBody)
	}
	if until := jsv.Trim(jsv.Text(taskConfig.Val("until"))); until != "" {
		parts = append(parts, prompts.Render("runtime/routine_until.md", map[string]string{"task_id": fmt.Sprint(taskID), "until": until}))
	}
	if note := buildLastRunNote(lastRunRow); note != "" {
		parts = append(parts, note)
	}
	checks := routineChecks(taskConfig)
	if note := checksNote(checks); note != "" {
		parts = append(parts, note)
	}
	parts = append(parts, conditionNotes...)
	if meta.resumeNote != "" {
		parts = append(parts, meta.resumeNote)
	}
	if event := triggerEventText(meta.triggerPayload); event != "" {
		parts = append(parts, event)
	}
	if notifyHint != "" {
		parts = append(parts, notifyHint)
	}
	basePrompt := strings.Join(parts, "\n\n")

	convID := r.getOrCreateTaskConversation(ctx, userID, taskID, taskName, agentID)
	var chatCtx ChatContext
	if checkInHere && notifyTarget != nil && r.cfg.Messaging != nil {
		if c, err := r.cfg.Messaging.CheckInContext(ctx, userID, agentID, *notifyTarget); err == nil {
			chatCtx = c
		}
	}

	triggerSource := orString(meta.triggerSource, meta.triggerType)
	model := jsv.Trim(jsv.Text(taskConfig.Val("model")))
	allowMultiple := taskConfig.Val("allowMultipleMessages") == true || taskConfig.Val("allow_multiple_messages") == true

	var completedRunID string
	var recoveryNote string
	var lastErr error
	var delivery *Delivery

	for attempt := 0; attempt <= maxAutonomousRetries; attempt++ {
		// What a failed attempt held back to send is not this attempt's.
		delivery = &Delivery{NotifyTarget: notifyTarget}
		if r.cfg.Engine == nil {
			lastErr = errors.New("task engine is not configured")
			break
		}
		req := RunRequest{
			UserID:                         userID,
			AgentID:                        agentID,
			Prompt:                         basePrompt + recoveryNote,
			Model:                          model,
			Title:                          taskName,
			TriggerType:                    meta.triggerType,
			TriggerSource:                  triggerSource,
			ConversationID:                 convID,
			TaskID:                         taskID,
			ScheduledAt:                    executionInstant,
			AllowMultipleProactiveMessages: allowMultiple,
			CheckInHere:                    checkInHere,
			PriorMessages:                  chatCtx.PriorMessages,
			PriorSummary:                   chatCtx.PriorSummary,
			Context:                        meta.triggerPayload,
			ResumedFromRunID:               meta.resumedFromRunID,
			Delivery:                       delivery,
		}
		if attempt == 0 && meta.runID != "" {
			req.RunID = meta.runID
		}
		if !meta.oneTime && meta.triggerPayload == nil && (meta.triggerType == "schedule" || meta.manual) {
			req.Resumable = &ResumableTask{TaskID: taskID, ScheduledAt: executionInstant, TriggerSource: triggerSource}
		}

		res, err := r.cfg.Engine.RunTask(ctx, req)
		completedRunID = res.RunID
		if err == nil {
			if r.isStopping() || ctx.Err() != nil {
				return skippedResult("runtime_stopping").Set("runId", completedRunID)
			}
			if checkInHere && !expiry.IsZero() && !r.now().Before(expiry) {
				return skippedResult("check_in_expired").Set("runId", completedRunID)
			}
			if checkInHere {
				current, err := r.repo.get(ctx, taskID, userID)
				if err != nil {
					lastErr = err
					break
				}
				if current == nil || !current.Enabled || !slices.Equal(current.Triggers, task.Triggers) || current.TaskConfig != task.TaskConfig {
					return skippedResult("check_in_changed").Set("runId", completedRunID)
				}
			}
			// The run is checked before anything it produced is delivered, so a
			// failing run is retried instead of reported.
			if err = r.verifyRun(ctx, checks, r.evidence(res, delivery)); err == nil {
				if deliveryErr := r.deliverTaskResultIfNeeded(ctx, userID, agentID, taskID, res.Result, delivery, deliveryScope); deliveryErr != nil {
					lastErr = deliveryErr
					break
				}
				r.release(ctx, taskID, userID)
				r.emit(userID, "tasks:task_complete", jsv.NewObject().Set("taskId", float64(taskID)).Set("result", res.Result))
				r.record(ctx, lifecycle{userID: userID, taskID: taskID, name: taskName, agentID: agentID,
					kind: "task_completed", runID: completedRunID, meta: meta})
				return res.Result
			}
		}

		if (errors.Is(err, context.Canceled) || ctx.Err() != nil) && r.isStopping() {
			return skippedResult("runtime_stopping").Set("runId", completedRunID)
		}
		// Retrying at once cannot help a run no model could carry: it waits for
		// one instead.
		if r.outage(err) {
			if holdable(meta) {
				r.hold(ctx, task, agentID, meta, notifyTarget)
			}
			r.record(ctx, lifecycle{userID: userID, taskID: taskID, name: taskName, agentID: agentID,
				kind: "task_skipped", runID: completedRunID, reason: "models_unavailable", err: err.Error(), meta: meta})
			r.emit(userID, "tasks:task_skipped", jsv.NewObject().Set("taskId", float64(taskID)).
				Set("reason", "models_unavailable").Set("timestamp", jsv.ISO(r.now())))
			return skippedResult("models_unavailable").Set("runId", completedRunID).Set("error", err.Error())
		}
		if completedRunID != "" {
			_ = r.repo.markRunFailed(ctx, completedRunID, userID, err.Error())
		}

		lastErr = err
		if attempt >= maxAutonomousRetries {
			break
		}
		completedRunID = ""
		recoveryNote = "\n\n[SYSTEM: Previous task attempt failed]\nError: " + err.Error() +
			"\nContinue autonomously end-to-end, retrying failed steps safely and using alternate tools when appropriate."
		r.emit(userID, "tasks:task_running", jsv.NewObject().Set("taskId", float64(taskID)).
			Set("timestamp", jsv.ISO(r.now())).Set("retry", float64(attempt+1)))
	}

	if lastErr == nil {
		lastErr = errors.New("Routine execution failed.")
	}
	r.log.Error("task execution failed", "task", taskID, "error", lastErr)
	r.release(ctx, taskID, userID)
	if !checkInHere && !errors.Is(lastErr, errDeliveryFailed) && r.cfg.Notices != nil {
		msg := r.cfg.Notices.Fixed(ctx, userID, agentID, "routineFailed", map[string]string{"name": taskName})
		_ = r.deliverTaskResultIfNeeded(ctx, userID, agentID, taskID, jsv.NewObject().Set("content", msg), delivery, "")
	}
	r.emit(userID, "tasks:task_skipped", jsv.NewObject().Set("taskId", float64(taskID)).
		Set("reason", "execution_failed").Set("error", lastErr.Error()).Set("timestamp", jsv.ISO(r.now())))
	r.record(ctx, lifecycle{userID: userID, taskID: taskID, name: taskName, agentID: agentID,
		kind: "task_failed", runID: completedRunID, err: lastErr.Error(), meta: meta})
	return jsv.NewObject().Set("error", lastErr.Error()).Set("runId", orNil(completedRunID))
}

// firedSummary is the trigger that fired in a few words, or all of them when
// none did.
func (r *Runtime) firedSummary(task *taskRow, meta execMeta) string {
	if t := task.trigger(meta.triggerID); t != nil {
		return r.summarizeTrigger(t.Type, t.config())
	}
	return r.summarizeTriggers(task)
}

var errDeliveryFailed = errors.New("task delivery failed")

func (r *Runtime) resolveNotifyTarget(ctx context.Context, userID int64, agentID string, taskConfig *jsv.Object, meta execMeta) *Target {
	if taskConfig.Val("checkInHere") == true {
		target := notifyTargetOf(taskConfig.Val("notifyPlatform"), taskConfig.Val("notifyTo"))
		if target == nil || r.cfg.Messaging == nil || r.cfg.Messaging.IsRefusedSharedRecipient(userID, agentID, *target) {
			return nil
		}
		return target
	}
	if target := r.configuredNotifyTarget(userID, agentID, taskConfig); target != nil {
		return target
	}
	if triggerPayload := meta.triggerPayload; triggerPayload != nil {
		if a := r.adapter(meta.triggerType); a != nil && a.ReplyTarget != nil {
			if raw, ok := triggerPayload.Val("triggerEvent").(map[string]any); ok {
				if p, to, ok := a.ReplyTarget(raw); ok && p != "" && to != "" {
					return &Target{Platform: p, To: to}
				}
			}
		}
	}
	if r.cfg.Messaging == nil {
		return nil
	}
	recent, _ := r.repo.recentMessageTargets(ctx, userID, agentID, 20)
	for _, t := range recent {
		if r.cfg.Messaging.PlatformConnected(userID, agentID, t.Platform) &&
			!r.cfg.Messaging.IsRefusedSharedRecipient(userID, agentID, t) {
			copyT := t
			return &copyT
		}
	}
	return nil
}

func (r *Runtime) deliverTaskResultIfNeeded(ctx context.Context, userID int64, agentID string, taskID int64, result any, delivery *Delivery, deliveryScope string) error {
	if delivery == nil || delivery.NotifyTarget == nil || r.cfg.Messaging == nil {
		if deliveryScope != "" {
			return fmt.Errorf("%w: the original check-in chat is unavailable", errDeliveryFailed)
		}
		return nil
	}
	// FinalDelivered is no reason to skip: the engine sets it when the answer
	// reached the app, which is not the task's target.
	if delivery.NoResponse || len(delivery.Sent) > 0 {
		return nil
	}
	// A message the run sent with send_message was held until now: its
	// attachment goes with the answer, its text only when there is no answer.
	text, media := strings.TrimSpace(stringifyResult(result)), ""
	if staged := delivery.Staged; staged != nil && strings.TrimSpace(staged.Content) != "" {
		text, media = cmp.Or(text, strings.TrimSpace(staged.Content)), staged.MediaPath
	}
	if text == "" {
		return nil
	}
	// The result matters more than its attachment: one that can no longer go
	// out (the file is gone, the platform changed) does not take the text along.
	if media != "" {
		if err := r.cfg.Messaging.CheckAttachment(ctx, userID, agentID, *delivery.NotifyTarget, media); err != nil {
			r.log.Warn("Task attachment left out of the result", "task", taskID, "platform", delivery.NotifyTarget.Platform, "err", err)
			media = ""
		}
	}
	formatted := r.cfg.Messaging.FormatOutgoing(delivery.NotifyTarget.Platform, text)
	if strings.TrimSpace(formatted) == "[NO RESPONSE]" {
		delivery.NoResponse = true
		return nil
	}
	var runID string
	if o, ok := result.(*jsv.Object); ok {
		runID = jsv.Text(o.Val("runId"))
	}
	if _, err := r.cfg.Messaging.Send(ctx, SendRequest{
		UserID:        userID,
		AgentID:       agentID,
		Target:        *delivery.NotifyTarget,
		Message:       formatted,
		MediaPath:     media,
		RunID:         runID,
		TaskID:        taskID,
		DeliveryScope: deliveryScope,
	}); err != nil {
		return fmt.Errorf("%w: %v", errDeliveryFailed, err)
	}
	delivery.FinalDelivered = true
	delivery.Sent = append(delivery.Sent, formatted)
	return nil
}

// buildLastRunNote tells the next run what the previous run of the task
// delivered, so it reports only what is new since then.
func buildLastRunNote(last *lastRun) string {
	if last == nil {
		return ""
	}
	final := last.Final.String
	if final == "" {
		final = "(empty)"
	}
	outcome := "It sent nothing. Its result:\n" + final
	switch {
	case len(last.SentMessages) > 0:
		outcome = "It sent the user:\n" + strings.Join(last.SentMessages, "\n---\n")
	case last.Error.String != "":
		outcome = "It failed: " + last.Error.String
	}
	return strings.Join([]string{
		fmt.Sprintf("[Previous run of this task: %s UTC, %s]", last.CreatedAt, last.Status),
		outcome,
		"Do not repeat what that run already delivered; report only what is new since then.",
	}, "\n")
}

func (r *Runtime) getOrCreateTaskConversation(ctx context.Context, userID, taskID int64, taskName, agentID string) string {
	chatID := fmt.Sprintf("task:%d", taskID)
	if id, err := r.repo.taskConversation(ctx, userID, agentID, "tasks", chatID); err == nil && id != "" {
		return id
	}
	id, err := reqx.NewUUID()
	if err != nil {
		return ""
	}
	if taskName == "" {
		taskName = fmt.Sprintf("Task %d", taskID)
	}
	if err := r.repo.createTaskConversation(ctx, id, userID, agentID, "tasks", chatID, "Task — "+taskName); err != nil {
		return ""
	}
	return id
}
