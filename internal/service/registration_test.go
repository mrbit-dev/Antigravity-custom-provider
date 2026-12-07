package service

import (
	"context"
	"strings"
	"testing"
)

type recordingRunner struct {
	commands []Command
	failAt   int
}

func (r *recordingRunner) Run(_ context.Context, command Command) error {
	r.commands = append(r.commands, command)
	if r.failAt > 0 && len(r.commands) == r.failAt {
		return context.Canceled
	}
	return nil
}

func TestRegistrationCommands(t *testing.T) {
	for _, platform := range []string{"linux", "darwin", "windows"} {
		commands, err := RegistrationCommands(platform, "descriptor/path")
		if err != nil || len(commands) == 0 {
			t.Fatalf("platform=%s commands=%#v err=%v", platform, commands, err)
		}
	}
}

func TestRegistrationCommandsUseExecutableArguments(t *testing.T) {
	commands, err := RegistrationCommands("darwin", "descriptor/path")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(commands[0].Args, " "), "$(`") || strings.Contains(strings.Join(commands[0].Args, " "), "$(id") {
		t.Fatalf("shell substitution leaked into launchctl args: %#v", commands)
	}
	commands, err = RegistrationCommands("windows", `C:\Program Files\Arg Luna\arg-luna.cmd`)
	if err != nil {
		t.Fatal(err)
	}
	if commands[0].Args[4] != `"C:\Program Files\Arg Luna\arg-luna.cmd"` {
		t.Fatalf("windows task path not quoted: %#v", commands[0].Args)
	}
}

func TestApplyRegistrationUsesInjectedRunner(t *testing.T) {
	runner := &recordingRunner{}
	if err := ApplyRegistration(context.Background(), runner, "linux", "arg-luna.service"); err != nil {
		t.Fatal(err)
	}
	if len(runner.commands) != 2 || runner.commands[0].Name != "systemctl" {
		t.Fatalf("commands=%#v", runner.commands)
	}
}

func TestApplyUnregistrationUsesInjectedRunner(t *testing.T) {
	runner := &recordingRunner{}
	if err := ApplyUnregistration(context.Background(), runner, "windows", "arg-luna.cmd"); err != nil {
		t.Fatal(err)
	}
	if len(runner.commands) != 1 || runner.commands[0].Args[0] != "/Delete" {
		t.Fatalf("commands=%#v", runner.commands)
	}
}

func TestApplyRegistrationStopsOnFailure(t *testing.T) {
	runner := &recordingRunner{failAt: 1}
	if err := ApplyRegistration(context.Background(), runner, "linux", "arg-luna.service"); err == nil {
		t.Fatal("registration failure ignored")
	}
	if len(runner.commands) != 1 {
		t.Fatalf("commands=%#v", runner.commands)
	}
}
