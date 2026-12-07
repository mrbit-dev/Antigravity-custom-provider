package service

import (
	"context"
	"fmt"
	"os/exec"
	"os/user"
	"runtime"
	"strconv"
)

type Command struct {
	Name string
	Args []string
}

type CommandRunner interface {
	Run(context.Context, Command) error
}

type OSCommandRunner struct{}

func (OSCommandRunner) Run(ctx context.Context, command Command) error {
	if command.Name == "" {
		return fmt.Errorf("service command required")
	}
	return exec.CommandContext(ctx, command.Name, command.Args...).Run()
}

func RegistrationCommands(platform, descriptorPath string) ([]Command, error) {
	if descriptorPath == "" {
		return nil, fmt.Errorf("descriptor path required")
	}
	if platform == "" {
		platform = runtime.GOOS
	}
	switch platform {
	case "linux":
		return []Command{
			{Name: "systemctl", Args: []string{"--user", "daemon-reload"}},
			{Name: "systemctl", Args: []string{"--user", "enable", "--now", descriptorPath}},
		}, nil
	case "darwin":
		uid := ""
		if current, err := user.Current(); err == nil {
			uid = current.Uid
		}
		if _, err := strconv.ParseUint(uid, 10, 32); err != nil {
			if runtime.GOOS != "darwin" {
				uid = "0" // deterministic descriptor generation for cross-platform tests
			} else {
				return nil, fmt.Errorf("unable to determine macOS user id")
			}
		}
		return []Command{{Name: "launchctl", Args: []string{"bootstrap", "gui/" + uid, descriptorPath}}}, nil
	case "windows":
		return []Command{{Name: "schtasks.exe", Args: []string{"/Create", "/TN", "arg-luna", "/TR", `"` + descriptorPath + `"`, "/SC", "ONLOGON", "/F"}}}, nil
	default:
		return nil, fmt.Errorf("unsupported platform %s", platform)
	}
}

func UnregistrationCommands(platform, descriptorPath string) ([]Command, error) {
	if descriptorPath == "" {
		return nil, fmt.Errorf("descriptor path required")
	}
	if platform == "" {
		platform = runtime.GOOS
	}
	switch platform {
	case "linux":
		return []Command{{Name: "systemctl", Args: []string{"--user", "disable", "--now", descriptorPath}}, {Name: "systemctl", Args: []string{"--user", "daemon-reload"}}}, nil
	case "darwin":
		uid := ""
		if current, err := user.Current(); err == nil {
			uid = current.Uid
		}
		if _, err := strconv.ParseUint(uid, 10, 32); err != nil {
			return nil, fmt.Errorf("unable to determine macOS user id")
		}
		return []Command{{Name: "launchctl", Args: []string{"bootout", "gui/" + uid, descriptorPath}}}, nil
	case "windows":
		return []Command{{Name: "schtasks.exe", Args: []string{"/Delete", "/TN", "arg-luna", "/F"}}}, nil
	default:
		return nil, fmt.Errorf("unsupported platform %s", platform)
	}
}

func ApplyRegistration(ctx context.Context, runner CommandRunner, platform, descriptorPath string) error {
	return applyCommands(ctx, runner, "registration", RegistrationCommands, platform, descriptorPath)
}

func ApplyUnregistration(ctx context.Context, runner CommandRunner, platform, descriptorPath string) error {
	return applyCommands(ctx, runner, "unregistration", UnregistrationCommands, platform, descriptorPath)
}

func applyCommands(ctx context.Context, runner CommandRunner, operation string, build func(string, string) ([]Command, error), platform, descriptorPath string) error {
	if runner == nil {
		return fmt.Errorf("command runner required")
	}
	commands, err := build(platform, descriptorPath)
	if err != nil {
		return err
	}
	for _, command := range commands {
		if err := runner.Run(ctx, command); err != nil {
			return fmt.Errorf("service %s %s: %w", operation, command.Name, err)
		}
	}
	return nil
}
