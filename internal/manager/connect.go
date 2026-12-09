package manager

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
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
		return cli.Errorf("CONNECT_USAGE", "Run %s with the command the app shows under Devices › Add device.", a.UI.Command("neoagent connect <server> <code>"))
	}
	home, _ := os.UserHomeDir()
	workspace, _ := cli.FlagValue(args, "--workspace")
	if workspace == "" {
		workspace = home
	}
	if abs, err := filepath.Abs(workspace); err == nil {
		workspace = abs
	}
	label, _ := cli.FlagValue(args, "--label")
	if label == "" {
		label, _ = os.Hostname()
	}
	if old, err := companion.LoadConfig(a.companionConfigPath()); err == nil {
		a.UI.Warn("This machine was connected to " + old.Server + "; that connection is replaced.")
		_ = companion.Remove(ctx, old)
	}

	a.UI.Title("Connecting this machine", "It becomes a device NeoAgent can run commands on.")
	a.UI.Blank()
	var cfg *companion.Config
	steps := []cli.Step{
		{Label: cli.Label{Doing: "Checking the code", Done: "Code accepted"}, Run: func() error {
			var err error
			if cfg, err = companion.Pair(ctx, positional[0], positional[1], label, workspace); err != nil {
				return err
			}
			return cfg.Save(a.companionConfigPath())
		}},
	}
	background := !cli.HasFlag(args, "--no-service")
	if background {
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
	a.UI.OK(label + " is a device of " + cfg.Server)
	a.UI.Note("Files the agent sees are under " + workspace + "; commands run as " + currentUser() + ". Pause or remove it in the app under Devices.")
	if !background {
		a.UI.Note("Keep it connected with " + a.UI.Command("neoagent connect run") + ".")
	}
	return nil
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
