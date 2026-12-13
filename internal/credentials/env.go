package credentials

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const maxCommandBindings = 8

// CommandEnv resolves env bindings into the variables one command receives on
// the computer rc names. rc.DeviceTarget must be the resolved target
// ("cloud", "daytona", "local:<id>"): a binding limited to some computers is
// refused anywhere else, and on an unresolved target. Every value is
// remembered for the run, so its later tool results are scrubbed of it.
func (b *Broker) CommandEnv(ctx context.Context, userID int64, agentID string, bindingIDs []string, rc RunContext) (map[string]string, error) {
	if len(bindingIDs) == 0 {
		return nil, nil
	}
	if len(bindingIDs) > maxCommandBindings {
		return nil, fmt.Errorf("A command can use at most %d credential bindings.", maxCommandBindings)
	}
	sc, err := b.scope(ctx, userID, agentID)
	if err != nil {
		return nil, err
	}
	computer := rc.DeviceTarget
	if computer == "" {
		computer = "the default computer"
	}
	env := map[string]string{}
	var released []string
	for _, id := range bindingIDs {
		r, err := b.bindingRow(ctx, sc, strings.TrimSpace(id))
		if err != nil {
			return nil, err
		}
		bd, err := b.decode(r)
		if err != nil {
			return nil, err
		}
		if bd == nil || bd.usageType != "env" {
			return nil, fmt.Errorf("Environment credential binding %s not found.", id)
		}
		target := strings.Join(bd.targetConfig.Variables, ",") + " on " + computer
		vars, err := func() (map[string]string, error) {
			if !allowsComputer(bd.targetConfig.Computers, rc.DeviceTarget) {
				return nil, fmt.Errorf("Credential binding %s may not be used on %s.", bd.alias, computer)
			}
			return useItem(b, ctx, sc, bd, func(item Item) (map[string]string, error) {
				out := map[string]string{}
				for name, ref := range bd.fields.Variables {
					value := item.Read(ref)
					if value == "" {
						return nil, fmt.Errorf("The item field for %s is empty.", name)
					}
					if _, taken := env[name]; taken {
						return nil, fmt.Errorf("Two credential bindings set %s.", name)
					}
					out[name] = value
				}
				return out, nil
			})
		}()
		if err != nil {
			_ = b.audit(ctx, sc, credentialRef{binding: bd.id}, "command_env", target, "failed", err, rc.RunID)
			return nil, err
		}
		for name, value := range vars {
			env[name] = value
			released = append(released, value)
		}
		if err := b.audit(ctx, sc, credentialRef{binding: bd.id}, "command_env", target, "success", nil, rc.RunID); err != nil {
			return nil, err
		}
	}
	if len(env) == 0 {
		return nil, errors.New("The credential bindings set no variables.")
	}
	b.released.add(rc.RunID, b.now(), released...)
	return env, nil
}
