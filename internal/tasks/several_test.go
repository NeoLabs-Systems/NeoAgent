package tasks

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/NeoLabs-Systems/neoagent/internal/tasks/jsv"
	"github.com/NeoLabs-Systems/neolabs-go/dbx"
)

// storedTask stores an enabled task with triggers given as type, config pairs.
func storedTask(t *testing.T, db *dbx.DB, name, config string, triggers ...string) int64 {
	t.Helper()
	res, err := db.W.Exec(`INSERT INTO scheduled_tasks (user_id, agent_id, name, task_type, task_config, enabled)
		VALUES (1, 'main', ?, 'agent_prompt', ?, 1)`, name, config)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	for i := 0; i+1 < len(triggers); i += 2 {
		if _, err := db.W.Exec(`INSERT INTO task_triggers (task_id, position, type, config) VALUES (?, ?, ?, ?)`, id, i, triggers[i], triggers[i+1]); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func object(t *testing.T, text string) *jsv.Object {
	t.Helper()
	o := jsv.ParseObject(text)
	if o == nil {
		t.Fatalf("not an object: %s", text)
	}
	return o
}

func runtimeForTriggers(t *testing.T) (*Runtime, *stubEngine) {
	t.Helper()
	eng := &stubEngine{resp: RunResult{RunID: "run", Result: jsv.NewObject().Set("content", "ok")}}
	rt, _, _ := newTestRuntime(t, eng)
	return rt, eng
}

func triggersOf(t *testing.T, rt *Runtime, id int64) []triggerRow {
	t.Helper()
	row, err := rt.repo.get(context.Background(), id, 1)
	if err != nil || row == nil {
		t.Fatalf("task %d: %v", id, err)
	}
	return row.Triggers
}

func TestAnyOfSeveralTriggersStartsTheRoutine(t *testing.T) {
	rt, eng := runtimeForTriggers(t)
	ctx := context.Background()
	created, err := rt.CreateTask(ctx, 1, "main", object(t, `{"name":"Both","prompt":"go","triggers":[
		{"type":"schedule","config":{"mode":"recurring","cronExpression":"0 7 * * *"}},
		{"type":"wearable_connection_changed","config":{"transition":"connected"}},
		{"type":"wearable_connection_changed","config":{"transition":"connected"}},
		{"type":"messaging_platform_disconnected","config":{}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if n := len(created.Val("triggers").([]any)); n != 3 {
		t.Fatalf("%d triggers, want 3 (the repeated one counts once)", n)
	}
	if created.Val("triggerType") != "schedule" || created.Val("nextRun") == nil {
		t.Fatalf("older clients see the first trigger: %v", jsv.Stringify(created))
	}
	rt.HandleEvent("wearable", "connection_changed", map[string]any{"userId": int64(1), "deviceId": "d", "transition": "connected", "occurredAt": "t1"})
	rt.HandleEvent("messaging", "platform_disconnected", map[string]any{"userId": int64(1), "platform": "slack", "reason": "logout", "occurredAt": "t2"})
	rt.Wait()
	if len(eng.runs) != 2 {
		t.Fatalf("%d runs, want one per event", len(eng.runs))
	}
}

func TestChangingOneTriggerLeavesTheOthers(t *testing.T) {
	rt, _ := runtimeForTriggers(t)
	ctx := context.Background()
	created, err := rt.CreateTask(ctx, 1, "main", object(t, `{"name":"A","prompt":"go","triggers":[
		{"type":"schedule","config":{"cronExpression":"0 7 * * *"}},{"type":"wearable_connection_changed","config":{"transition":"connected"}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	id := int64(jsv.Number(created.Val("id")))
	before := triggersOf(t, rt, id)
	for _, tr := range before {
		if err := rt.repo.markTriggered(ctx, tr.ID, "seen"); err != nil {
			t.Fatal(err)
		}
	}
	update := func(text string) []triggerRow {
		t.Helper()
		if _, err := rt.UpdateTask(ctx, id, 1, object(t, text)); err != nil {
			t.Fatal(err)
		}
		return triggersOf(t, rt, id)
	}

	if got := update(`{"name":"B"}`); !slices.EqualFunc(got, before, func(a, b triggerRow) bool { return a.ID == b.ID }) || got[0].Fingerprint != "seen" {
		t.Fatalf("a new name touched the triggers: %+v", got)
	}
	got := update(`{"addTriggers":[{"type":"messaging_platform_disconnected","config":{}}],"removeTriggers":[` + jsv.NumberString(float64(before[0].ID)) + `]}`)
	if len(got) != 2 || got[0].ID != before[1].ID || got[0].Fingerprint != "seen" || got[1].Type != "messaging_platform_disconnected" {
		t.Fatalf("after adding and removing: %+v", got)
	}
	// An older client changes the one trigger it knows: the first.
	got = update(`{"triggerType":"schedule","triggerConfig":{"cronExpression":"0 8 * * *"}}`)
	if len(got) != 2 || got[0].ID != before[1].ID || got[0].Type != "schedule" || got[0].Fingerprint != "" || got[1].Type != "messaging_platform_disconnected" {
		t.Fatalf("after an older client's change: %+v", got)
	}
	if got = update(`{"triggers":[]}`); len(got) != 0 {
		t.Fatalf("triggers left: %+v", got)
	}
	if _, err := rt.UpdateTask(ctx, id, 1, object(t, `{"removeTriggers":[999]}`)); err == nil {
		t.Fatal("removed a trigger that is not there")
	}
	if _, err := rt.UpdateTask(ctx, id, 1, object(t, `{"triggers":[{"type":"webhook"},{"type":"webhook","config":{"sourceLabel":"x"}}]}`)); err == nil {
		t.Fatal("took two webhook addresses")
	}
}

func TestAOneTimeTriggerGoesAndTheRoutineStaysWithTheOthers(t *testing.T) {
	rt, eng := runtimeForTriggers(t)
	ctx := context.Background()
	past := jsv.ISO(time.Now().Add(-time.Minute))
	id := storedTask(t, rt.cfg.DB, "Once and daily", `{"prompt":"go"}`,
		"schedule", `{"mode":"one_time","runAt":"`+past+`"}`, "schedule", `{"mode":"recurring","cronExpression":"0 7 * * *"}`)
	if err := rt.runDueOneTimeTasks(ctx); err != nil {
		t.Fatal(err)
	}
	rt.Wait()
	if left := triggersOf(t, rt, id); len(eng.runs) != 1 || len(left) != 1 || left[0].expression() != "0 7 * * *" {
		t.Fatalf("runs %d, triggers %+v", len(eng.runs), left)
	}
}

// ---- conditions ------------------------------------------------------------------

type stubJudge struct {
	holds bool
	err   error
	asked []string
}

func (j *stubJudge) Holds(_ context.Context, _ int64, _, statement, facts string) (bool, string, error) {
	j.asked = append(j.asked, statement+"|"+facts)
	return j.holds, "because", j.err
}

func check(t *testing.T, rt *Runtime, conditions string, event string, now time.Time) (string, *conditionCheck) {
	t.Helper()
	normalized, err := rt.normalizeConditions(rt.validation(context.Background(), 1, "main", 0), object(t, conditions))
	if err != nil {
		t.Fatalf("%s: %v", conditions, err)
	}
	s := &conditionCheck{r: rt, userID: 1, agentID: "main", trigger: "gmail_message_received", now: now}
	if event != "" {
		s.event = object(t, event)
	}
	return s.holds(context.Background(), normalized, ""), s
}

func TestConditions(t *testing.T) {
	rt, _ := runtimeForTriggers(t)
	if _, err := rt.cfg.DB.W.Exec(`INSERT INTO user_settings (user_id, key, value) VALUES (1, 'timezone', '"Europe/Berlin"')`); err != nil {
		t.Fatal(err)
	}
	web := &stubWeb{}
	web.set("https://api.example/x", `{"price":12}`)
	rt.cfg.Web = web
	mail := `{"subject":"Your Invoice 12","from":"a@b.example","items":[{"title":"one"},{"title":"two"}],"count":3}`
	friday := time.Date(2026, 12, 18, 22, 30, 0, 0, time.UTC) // 23:30 in Berlin
	saturday := friday.Add(7 * time.Hour)                     // 06:30
	for _, c := range []struct {
		conditions, event string
		now               time.Time
		want              string
	}{
		{`{"kind":"time","after":"22:00","before":"07:00","days":["fri"]}`, "", friday, conditionMet},
		{`{"kind":"time","after":"22:00","before":"07:00","days":["fri"]}`, "", saturday, conditionMet},
		{`{"kind":"time","after":"22:00","before":"07:00","days":["sat"]}`, "", saturday, conditionUnmet},
		{`{"kind":"time","after":"8:00","before":"18:00"}`, "", friday, conditionUnmet},
		{`{"kind":"time","after":"8:00","before":"18:00","not":true}`, "", friday, conditionMet},
		{`{"kind":"event","path":"subject","contains":"invoice"}`, mail, friday, conditionMet},
		{`{"kind":"event","path":"items.*.title","equals":"two"}`, mail, friday, conditionMet},
		{`{"kind":"event","path":"count","above":5}`, mail, friday, conditionUnmet},
		{`{"kind":"event","path":"missing","contains":"x"}`, mail, friday, conditionUnmet},
		{`{"kind":"event","path":"subject","contains":"x"}`, "", friday, conditionNeutral},
		{`{"kind":"event","path":"subject","contains":"x","trigger":"world_news"}`, mail, friday, conditionNeutral},
		{`{"kind":"state","type":"web_watch","config":{"url":"https://api.example/x","mode":"json","path":"price","above":10}}`, "", friday, conditionMet},
		{`{"kind":"state","type":"web_watch","config":{"url":"https://api.example/x","mode":"json","path":"cost","above":10}}`, "", friday, conditionUnknown},
		{`{"match":"any","items":[{"kind":"event","path":"subject","contains":"nope"},{"match":"all","items":[{"kind":"time","days":["fri"]},{"kind":"event","path":"count","below":4}]}]}`, mail, friday, conditionMet},
		{`{"match":"all","items":[{"kind":"event","path":"subject","contains":"nope"},{"kind":"time","days":["fri"]}]}`, mail, friday, conditionUnmet},
	} {
		if got, s := check(t, rt, c.conditions, c.event, c.now); got != c.want {
			t.Errorf("%s = %s, want %s (%v)", c.conditions, got, c.want, s.leaves)
		}
	}
	for _, bad := range []string{
		`{"kind":"time"}`, `{"kind":"time","after":"25:00"}`, `{"kind":"time","days":["xyz"]}`, `{"kind":"event","path":"subject"}`,
		`{"kind":"state","type":"world_news","config":{}}`, `{"kind":"state","type":"web_watch","config":{"url":"https://a.example"}}`,
		`{"kind":"state","type":"web_watch","config":{"url":"http://127.0.0.1/","contains":"x"}}`, `{"kind":"ai"}`, `{"kind":"run_shell"}`,
		`{"match":"some","items":[{"kind":"ai","text":"x"}]}`,
		`{"items":[{"items":[{"items":[{"items":[{"kind":"ai","text":"x"}]}]}]}]}`,
	} {
		if _, err := rt.normalizeConditions(rt.validation(context.Background(), 1, "main", 0), object(t, bad)); err == nil || !IsConditionsError(err) {
			t.Errorf("%s was taken (%v)", bad, err)
		}
	}
	if got, err := rt.normalizeConditions(nil, object(t, `{"items":[]}`)); got != nil || err != nil {
		t.Errorf("an empty group is no condition: %v, %v", got, err)
	}
}

func TestTheModelIsAskedOnlyWhenItsAnswerMatters(t *testing.T) {
	rt, _ := runtimeForTriggers(t)
	judge := &stubJudge{holds: true}
	rt.cfg.Judge = judge
	const both = `{"items":[{"kind":"ai","text":"It is urgent"},{"kind":"event","path":"subject","contains":"invoice"}]}`
	if got, _ := check(t, rt, both, `{"subject":"Lunch"}`, time.Now()); got != conditionUnmet || len(judge.asked) != 0 {
		t.Fatalf("%s after %d questions", got, len(judge.asked))
	}
	if got, _ := check(t, rt, both, `{"subject":"Invoice"}`, time.Now()); got != conditionMet || len(judge.asked) != 1 || !strings.Contains(judge.asked[0], "Invoice") {
		t.Fatalf("%s after %q", got, judge.asked)
	}
	// Without a model the run itself decides.
	judge.err = errNoModel
	if got, s := check(t, rt, both, `{"subject":"Invoice"}`, time.Now()); got != conditionMet || len(s.notes) != 1 || !strings.Contains(s.notes[0], "It is urgent") {
		t.Fatalf("%s with notes %q", got, s.notes)
	}
}

func TestARoutineHoldsBackWhileItsConditionsDoNotHold(t *testing.T) {
	rt, eng := runtimeForTriggers(t)
	ctx := context.Background()
	created, err := rt.CreateTask(ctx, 1, "main", object(t, `{"name":"Phone","prompt":"go",
		"triggers":[{"type":"android_notification_received","config":{}}],
		"conditions":{"kind":"event","path":"title","contains":"bank"}}`))
	if err != nil {
		t.Fatal(err)
	}
	id := int64(jsv.Number(created.Val("id")))
	notify := func(title, at string) {
		rt.HandleEvent(androidNotificationAdapter.Event.Source, androidNotificationAdapter.Event.Name, map[string]any{"userId": int64(1), "agentId": "main",
			"appPackage": "app", "title": title, "body": "", "receivedAt": at, "postedAt": at, "notificationId": at, "deviceId": "d", "actionTaken": "none"})
		rt.Wait()
	}
	notify("Lunch", "2026-12-18T10:00:00Z")
	list, _ := rt.ListTasks(ctx, 1, "main")
	skip, _ := list[0].Val("lastSkip").(*jsv.Object)
	if len(eng.runs) != 0 || skip.Val("reason") != "conditions_not_met" || list[0].Val("lastRun") != nil {
		t.Fatalf("runs %d, skip %v", len(eng.runs), jsv.Stringify(skip))
	}
	// Run now is the owner's own decision.
	if _, err := rt.RunTaskNow(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	rt.Wait()
	notify("Your bank", "2026-12-18T11:00:00Z")
	if list, _ = rt.ListTasks(ctx, 1, "main"); len(eng.runs) != 2 || list[0].Val("lastSkip") != nil {
		t.Fatalf("runs %d, task %v", len(eng.runs), jsv.Stringify(list[0]))
	}
}

func TestAnUnreadableConditionWaitsAndThenGivesUp(t *testing.T) {
	rt, eng := runtimeForTriggers(t)
	rt.cfg.Web = &stubWeb{}
	ctx := context.Background()
	id := storedTask(t, rt.cfg.DB, "Once", `{"prompt":"go"}`, "schedule", `{"mode":"one_time","runAt":"`+jsv.ISO(time.Now().Add(-time.Minute))+`"}`)
	set := func(q string, args ...any) {
		t.Helper()
		if _, err := rt.cfg.DB.W.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	set(`UPDATE scheduled_tasks SET conditions_json = ? WHERE id = ?`,
		`{"match":"all","items":[{"kind":"state","type":"web_watch","config":{"url":"https://down.example","mode":"json","path":"a","equals":"1"}}]}`, id)
	due := func() {
		if err := rt.runDueOneTimeTasks(ctx); err != nil {
			t.Fatal(err)
		}
		rt.Wait()
	}
	due()
	if left := triggersOf(t, rt, id); len(left) != 1 || len(eng.runs) != 0 {
		t.Fatalf("it did not wait: %+v, %d runs", left, len(eng.runs))
	}
	set(`UPDATE task_triggers SET config = json_set(config, '$.runAt', ?)`, jsv.ISO(time.Now().Add(-conditionPatience-time.Minute)))
	due()
	if row, _ := rt.repo.get(ctx, id, 1); row != nil || len(eng.runs) != 0 {
		t.Fatalf("still waiting: %+v", row)
	}
}

// ---- blocks ----------------------------------------------------------------------

func TestEveryTriggerHasABlockInEveryLanguage(t *testing.T) {
	rt, _ := runtimeForTriggers(t)
	english := blockTexts()["en"]
	if len(blockTexts()) != 24 {
		t.Fatalf("%d languages", len(blockTexts()))
	}
	for lang, texts := range blockTexts() {
		for key := range english {
			if strings.TrimSpace(texts[key]) == "" {
				t.Errorf("%s lacks %s", lang, key)
			}
		}
		if len(texts) != len(english) {
			t.Errorf("%s has %d texts, English %d", lang, len(texts), len(english))
		}
	}
	catalog, err := blockCatalog("de-DE")
	if err != nil {
		t.Fatal(err)
	}
	blocks := map[string]TriggerBlock{}
	for _, b := range catalog.Triggers {
		blocks[b.Type] = b
	}
	for _, a := range rt.Adapters() {
		b, ok := blocks[a.Type]
		if !ok {
			if a.Type != manualType {
				t.Errorf("%s has no block", a.Type)
			}
			continue
		}
		if state := a.Poll != nil && a.Poll.State != nil; state != (b.State != nil) {
			t.Errorf("%s: usable as a state %v, block says %v", a.Type, state, b.State != nil)
		}
		values := map[string]bool{}
		for _, v := range b.Event {
			if values[v.Label] {
				t.Errorf("%s: two values are called %s", a.Type, v.Label)
			}
			values[v.Label] = true
		}
		delete(blocks, a.Type)
	}
	for typ := range blocks {
		t.Errorf("block %s has no trigger", typ)
	}
	for _, k := range catalog.Conditions {
		if conditionKindOf(k.Kind) == nil || k.Label == "" {
			t.Errorf("condition block %+v", k)
		}
	}
	if len(catalog.Conditions) != len(conditionKinds) {
		t.Errorf("%d condition blocks for %d kinds", len(catalog.Conditions), len(conditionKinds))
	}
	if label := catalog.Triggers[0].Label; label == english["schedule"] || label == "schedule" {
		t.Errorf("not in German: %q", catalog.Triggers[0].Label)
	}
}

func TestPreviewStoresNothing(t *testing.T) {
	rt, eng := runtimeForTriggers(t)
	web := &stubWeb{}
	web.set("https://a.example/x", `{"n":3}`)
	rt.cfg.Web = web
	ctx := context.Background()
	got, err := rt.PreviewTask(ctx, 0, 1, "main", object(t, `{"triggers":[{"type":"schedule","config":{"cronExpression":"0 7 * * *"}},
		{"type":"web_watch","config":{"url":"https://a.example/x","mode":"json","path":"n"}}],
		"conditions":[{"kind":"event","path":"value","above":5},{"kind":"ai","text":"It matters"}]}`), true)
	if err != nil {
		t.Fatal(err)
	}
	text := jsv.Stringify(got)
	if got.Val("nextRun") == nil || got.Val("conditionsNow") != conditionUnmet || !strings.Contains(text, conditionUnchecked) || !strings.Contains(text, `latestEvent`) {
		t.Fatalf("preview = %s", text)
	}
	if list, _ := rt.ListTasks(ctx, 1, "main"); len(list) != 0 || len(eng.runs) != 0 {
		t.Fatal("the preview left something behind")
	}
}

func TestPortableRoutinesKeepTriggersAndConditions(t *testing.T) {
	rt, _ := runtimeForTriggers(t)
	ctx := context.Background()
	if _, err := rt.CreateTask(ctx, 1, "main", object(t, `{"name":"Pair","prompt":"go","triggers":[
		{"type":"schedule","config":{"cronExpression":"0 7 * * *"}},{"type":"wearable_connection_changed","config":{"transition":"connected"}}],
		"conditions":{"match":"any","items":[{"kind":"time","days":["mon"]},{"kind":"ai","text":"x"}]}}`)); err != nil {
		t.Fatal(err)
	}
	out, err := rt.ExportRoutines(ctx, 1, "main")
	if err != nil || len(out) != 1 {
		t.Fatalf("%v, %v", out, err)
	}
	list, _ := rt.ListTasks(ctx, 1, "main")
	if err := rt.DeleteTask(ctx, int64(jsv.Number(list[0].Val("id"))), 1); err != nil {
		t.Fatal(err)
	}
	_, plans, err := rt.SyncRoutines(ctx, 1, "main", nil, out)
	if err != nil || plans[0].Status != PlanInstalled {
		t.Fatalf("%+v, %v", plans, err)
	}
	after, _ := rt.ListTasks(ctx, 1, "main")
	if len(after[0].Val("triggers").([]any)) != 2 || jsv.Stringify(after[0].Val("conditions")) != jsv.Stringify(list[0].Val("conditions")) {
		t.Fatalf("installed %s", jsv.Stringify(after[0]))
	}
}

func TestAGmailEventSaysWhoWroteAndAboutWhat(t *testing.T) {
	tool := func(name string, args *jsv.Object) (any, error) {
		if args.Val("path") != "/gmail/v1/users/me/messages/m1" {
			t.Fatalf("path %v", args.Val("path"))
		}
		return object(t, `{"status":200,"data":{"snippet":"Hi","payload":{"headers":[{"name":"Subject","value":"Invoice"},{"name":"FROM","value":"a@b.example"},{"name":"X-Other","value":"no"}]}}}`), nil
	}
	got, err := enrichGmail(tool, event("gmail", "messageId", "m1", "threadId", nil))
	want := `{"triggerEvent":{"provider":"gmail","messageId":"m1","threadId":null,"subject":"Invoice","from":"a@b.example","snippet":"Hi"}}`
	if err != nil || jsv.Stringify(got) != want {
		t.Fatalf("%s, %v", jsv.Stringify(got), err)
	}
}
