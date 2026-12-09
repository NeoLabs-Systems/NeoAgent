package manager

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/NeoLabs-Systems/neolabs-go/cli"
	"github.com/NeoLabs-Systems/neolabs-go/cli/service"

	"github.com/NeoLabs-Systems/neoagent/internal/companion"
)

// `neoagent connect` makes this machine a command-line device of a NeoAgent
// server elsewhere. Nothing of the server runs here: no database, no web app.

func (a *App) companionConfigPath() string { return companion.ConfigPath(a.Paths.DataDir) }

// companionService runs `neoagent connect run` with this computer.
func (a *App) companionService() (*service.Manager, error) {
	home, _ := os.UserHomeDir()
	spec := service.Spec{
		Label: "com.neoagent.connect", Name: "neoagent-connect", TaskName: "NeoAgent connect",
		Description: "NeoAgent — this machine as a device of your NeoAgent server",
		Program:     a.Exe, Args: []string{"connect", "run"}, WorkDir: home,
		Env: []service.EnvVar{
			{Key: "HOME", Value: home}, {Key: "NEOAGENT_HOME", Value: a.Paths.Home},
			{Key: "PATH", Value: servicePath()},
		},
		LogDir: a.Paths.LogDir, LogName: "neoagent-connect",
		PIDFile: filepath.Join(a.Paths.DataDir, "neoagent-connect.pid"),
	}
	return service.New(spec, Platform())
}

func (a *App) cmdConnect(ctx context.Context, args []string) error {
	positional := cli.Positionals(args, "--workspace", "--label")
	if len(positional) > 0 {
		switch positional[0] {
		case "run":
			return a.connectRun(ctx)
		case "status":
			return a.connectStatus()
		}
	}
	if len(positional) != 2 {
		return cli.Errorf("CONNECT_USAGE", "Run %s with the command the app shows under Devices › Add a computer.", a.UI.Command("neoagent connect <server> <code>"))
	}
	workspace, _ := cli.FlagValue(args, "--workspace")
	label, _ := cli.FlagValue(args, "--label")
	return a.connectMachine(ctx, connectRequest{
		Server: positional[0], Code: positional[1], Workspace: workspace, Label: label,
		Background: !cli.HasFlag(args, "--no-service"),
	})
}

// connectRequest is one pairing of this machine with a server.
type connectRequest struct {
	Server, Code, Workspace, Label string
	Background                     bool
}

func (a *App) connectMachine(ctx context.Context, req connectRequest) error {
	home, _ := os.UserHomeDir()
	if req.Workspace == "" {
		req.Workspace = home
	}
	if abs, err := filepath.Abs(expandHome(req.Workspace, home)); err == nil {
		req.Workspace = abs
	}
	if req.Label == "" {
		req.Label, _ = os.Hostname()
	}
	if old, err := companion.LoadConfig(a.companionConfigPath()); err == nil {
		a.UI.Warn("This machine was connected to " + old.Server + "; that connection is replaced.")
		_ = companion.Remove(ctx, old)
	}

	a.UI.Title("Connecting this machine", "It becomes a computer NeoAgent can run commands on.")
	a.UI.Blank()
	var cfg *companion.Config
	steps := []cli.Step{
		{Label: cli.Label{Doing: "Checking the code", Done: "Code accepted"}, Run: func() error {
			var err error
			if cfg, err = companion.Pair(ctx, req.Server, req.Code, req.Label, req.Workspace); err != nil {
				return err
			}
			return cfg.Save(a.companionConfigPath())
		}},
	}
	if req.Background {
		steps = append(steps, cli.Step{Label: cli.Label{Doing: "Starting it with this computer", Done: "Starts with this computer"}, Run: func() error {
			svc, err := a.companionService()
			if err != nil {
				return err
			}
			if err := svc.Install(); err != nil {
				return err
			}
			return svc.Launch()
		}})
	}
	if err := a.UI.RunSteps(false, steps...); err != nil {
		return err
	}
	a.UI.Blank()
	a.UI.OK(req.Label + " is a computer of " + cfg.Server)
	a.UI.Note("Files the agent sees are under " + req.Workspace + "; commands run as " + currentUser() + ". Pause or remove it in the app under Devices.")
	if !req.Background {
		a.UI.Note("Keep it connected with " + a.UI.Command("neoagent connect run") + ".")
	}
	return nil
}

// connectGuided is the installer's "Just connect this machine": it asks for
// what `neoagent connect` takes, one question at a time.
func (a *App) connectGuided(ctx context.Context) error {
	home, _ := os.UserHomeDir()
	a.UI.Blank()
	a.UI.Note("In the NeoAgent app, open Devices › Add a computer and choose " + a.UI.Bold("Has neoagent") + ". Paste that command here, or type the server address and code one by one.")
	a.UI.Blank()
	for {
		answer, err := a.UI.Ask("Command or server address", "")
		if err != nil {
			return err
		}
		server, code := parseConnectInput(answer)
		if server == "" {
			a.UI.Warn("Paste the command from the app, or type an address such as https://agent.example.com.")
			continue
		}
		if _, err := companion.NormalizeServer(server); err != nil {
			a.UI.Warn(err.Error())
			continue
		}
		for code == "" {
			if code, err = a.UI.Ask("Code", ""); err != nil {
				return err
			}
			code = strings.TrimSpace(code)
		}
		workspace, err := a.UI.Ask("Folder NeoAgent may work in", home)
		if err != nil {
			return err
		}
		err = a.connectMachine(ctx, connectRequest{Server: server, Code: code, Workspace: workspace, Background: true})
		if err == nil {
			return nil
		}
		a.UI.Warn(err.Error())
		again, cerr := a.UI.Confirm("Try again?", true)
		if cerr != nil {
			return cerr
		}
		if !again {
			a.UI.Note("When you have a new code, run " + a.UI.Command("neoagent connect <server> <code>") + ".")
			return cli.ErrCancelled
		}
	}
}

// parseConnectInput reads what the user pasted: the app's whole command (with
// or without the installer in front), "server code", or just the server.
func parseConnectInput(input string) (server, code string) {
	fields := strings.Fields(input)
	for i, f := range fields {
		if f == "connect" {
			fields = fields[i+1:]
			break
		}
	}
	if len(fields) > 0 {
		server = fields[0]
	}
	if len(fields) > 1 {
		code = fields[1]
	}
	return server, code
}

func expandHome(path, home string) string {
	if path == "~" {
		return home
	}
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(home, rest)
	}
	return path
}

// connectRun is the connection itself; the service runs it.
func (a *App) connectRun(ctx context.Context) error {
	cfg, err := companion.LoadConfig(a.companionConfigPath())
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	client := &companion.Client{Config: cfg, AppVersion: version(), Log: slog.New(slog.NewTextHandler(os.Stderr, nil))}
	err = client.Run(ctx)
	if errors.Is(err, companion.ErrRemoved) {
		// Stop the service too, so it does not knock on the door forever.
		if svc, serr := a.companionService(); serr == nil {
			svc.Uninstall()
		}
		_ = os.Remove(a.companionConfigPath())
	}
	return err
}

func (a *App) connectStatus() error {
	cfg, err := companion.LoadConfig(a.companionConfigPath())
	if err != nil {
		return err
	}
	svc, err := a.companionService()
	if err != nil {
		return err
	}
	a.UI.Section("Connection")
	a.UI.Item("ok", "Server", cfg.Server)
	a.UI.Item("ok", "Device", cfg.Label+" ("+cfg.DeviceID+")")
	a.UI.Item("ok", "Files", cfg.Workspace)
	if svc.Active() {
		a.UI.Item("ok", "Background", "running")
	} else {
		a.UI.Item("warn", "Background", "not running — start it with "+a.UI.Command("neoagent connect run"))
	}
	a.UI.Note("Logs: " + filepath.Join(a.Paths.LogDir, "neoagent-connect.log"))
	return nil
}

func (a *App) cmdDisconnect(ctx context.Context, _ []string) error {
	cfg, err := companion.LoadConfig(a.companionConfigPath())
	if err != nil {
		return err
	}
	if svc, err := a.companionService(); err == nil {
		svc.Uninstall()
	}
	if err := companion.Remove(ctx, cfg); err != nil {
		a.UI.Warn(err.Error() + " Remove it in the app under Devices.")
	}
	if err := os.Remove(a.companionConfigPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	a.UI.OK(fmt.Sprintf("%s is no longer a device of %s", cfg.Label, cfg.Server))
	return nil
}

func currentUser() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return os.Getenv("USERNAME")
}
