package cli

import (
	"context"
	"testing"
)

// A credential binding may name a variable in lower case (npm_config_token).
func TestCommandEnvKeepsLowercaseNames(t *testing.T) {
	env := CommandEnv(map[string]any{"npm_config_token": "s3cret", "API_KEY": "k", "1BAD": "x", "A B": "x", "N": 1.0})
	if len(env) != 2 || env["npm_config_token"] != "s3cret" || env["API_KEY"] != "k" {
		t.Fatalf("env %v", env)
	}
	e, err := NewExecutor()
	if err != nil {
		t.Skip(err)
	}
	if res := e.Execute(context.Background(), `printf %s "$npm_config_token"`, Options{Env: env}); res.Stdout != "s3cret" {
		t.Fatalf("stdout %q", res.Stdout)
	}
}
