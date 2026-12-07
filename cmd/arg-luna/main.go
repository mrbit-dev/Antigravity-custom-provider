package main

import (
	"arg-luna/internal/antigravity"
	"arg-luna/internal/config"
	"arg-luna/internal/mcp"
	"arg-luna/internal/plugin"
	"arg-luna/internal/release"
	"arg-luna/internal/router"
	"arg-luna/internal/server"
	"arg-luna/internal/service"
	"arg-luna/internal/telemetry"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

var version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "arg-luna:", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	cmd := "doctor"
	if len(args) > 0 {
		cmd = args[0]
	}
	store := config.NewStore("")
	switch cmd {
	case "version":
		fmt.Println(version)
		return nil
	case "doctor", "status":
		c, err := store.Load()
		if err != nil {
			return err
		}
		if cmd == "doctor" {
			return json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": true, "config": store.Path(), "providers": len(c.Providers)})
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"config": store.Path(), "server": c.Server, "providers": len(c.Providers)})
	case "serve":
		return serve(store)
	case "sync-antigravity":
		c, err := store.Load()
		if err != nil {
			return err
		}
		apply := false
		remove := false
		path := ""
		for _, arg := range args[1:] {
			switch arg {
			case "--apply":
				apply = true
			case "--remove":
				remove = true
			default:
				if len(arg) > 7 && arg[:7] == "--path=" {
					path = arg[7:]
				}
			}
		}
		res, err := antigravity.Sync(c, antigravity.SyncOptions{Path: path, DryRun: !apply, Remove: remove, Backup: true})
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(res)
	case "mcp":
		c, err := store.Load()
		if err != nil {
			return err
		}
		return mcp.Serve(os.Stdin, os.Stdout, c)
	case "install-plugin":
		root := ""
		dry := true
		for _, arg := range args[1:] {
			if arg == "--apply" {
				dry = false
			}
			if len(arg) > 7 && arg[:7] == "--path=" {
				root = arg[7:]
			}
		}
		if root == "" {
			root = filepath.Join(config.DefaultPath(), "..", "plugin")
		}
		res, err := plugin.Install(root, dry)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(res)
	case "service-descriptor":
		binary, err := os.Executable()
		if err != nil {
			return err
		}
		d, err := service.Generate(binary)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(d)
	case "service-install":
		binary, err := os.Executable()
		if err != nil {
			return err
		}
		root := ""
		apply := false
		for _, arg := range args[1:] {
			if arg == "--apply" {
				apply = true
			}
			if len(arg) > 7 && arg[:7] == "--path=" {
				root = arg[7:]
			}
		}
		d, err := service.Install(root, binary, !apply)
		if err != nil {
			return err
		}
		if apply {
			if err := service.ApplyRegistration(context.Background(), service.OSCommandRunner{}, d.Platform, d.Path); err != nil {
				return err
			}
		}
		return json.NewEncoder(os.Stdout).Encode(d)
	case "release-metadata":
		dir := "dist"
		manifestVersion := version
		for _, arg := range args[1:] {
			if len(arg) > 6 && arg[:6] == "--dir=" {
				dir = arg[6:]
			}
			if len(arg) > 10 && arg[:10] == "--version=" {
				manifestVersion = arg[10:]
			}
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		prov, err := release.MarshalMetadata(release.BuildProvenance(manifestVersion, "local-source", time.Now()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "provenance.json"), prov, 0600); err != nil {
			return err
		}
		sbom, err := release.MarshalMetadata(release.BuildSBOM(manifestVersion))
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dir, "sbom.json"), sbom, 0600)
	case "release-manifest":
		dir := "dist"
		manifestVersion := version
		for _, arg := range args[1:] {
			if len(arg) > 6 && arg[:6] == "--dir=" {
				dir = arg[6:]
			}
			if len(arg) > 10 && arg[:10] == "--version=" {
				manifestVersion = arg[10:]
			}
		}
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		manifest, err := release.BuildManifest(dir, manifestVersion, time.Now())
		if err != nil {
			return err
		}
		if err := release.WriteManifest(filepath.Join(dir, "manifest.json"), manifest); err != nil {
			return err
		}
		return release.WriteChecksums(filepath.Join(dir, "SHA256SUMS.txt"), manifest)
	case "release-verify":
		dir := "dist"
		manifestPath := ""
		for _, arg := range args[1:] {
			if len(arg) > 6 && arg[:6] == "--dir=" {
				dir = arg[6:]
			}
			if len(arg) > 11 && arg[:11] == "--manifest=" {
				manifestPath = arg[11:]
			}
		}
		if manifestPath == "" {
			manifestPath = filepath.Join(dir, "manifest.json")
		}
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			return err
		}
		var manifest release.Manifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			return err
		}
		return release.VerifyManifest(dir, manifest)
	case "release-sign":
		dir := "dist"
		manifestPath := ""
		for _, arg := range args[1:] {
			if len(arg) > 6 && arg[:6] == "--dir=" {
				dir = arg[6:]
			}
			if len(arg) > 11 && arg[:11] == "--manifest=" {
				manifestPath = arg[11:]
			}
		}
		if manifestPath == "" {
			manifestPath = filepath.Join(dir, "manifest.json")
		}
		key, err := release.DecodePrivateKey(os.Getenv("ARG_LUNA_SIGNING_PRIVATE_KEY"))
		if err != nil {
			return err
		}
		return release.SignManifest(manifestPath, key)
	case "release-sign-verify":
		dir := "dist"
		manifestPath := ""
		for _, arg := range args[1:] {
			if len(arg) > 6 && arg[:6] == "--dir=" {
				dir = arg[6:]
			}
			if len(arg) > 11 && arg[:11] == "--manifest=" {
				manifestPath = arg[11:]
			}
		}
		if manifestPath == "" {
			manifestPath = filepath.Join(dir, "manifest.json")
		}
		key, err := release.DecodePublicKey(os.Getenv("ARG_LUNA_SIGNING_PUBLIC_KEY"))
		if err != nil {
			return err
		}
		return release.VerifyManifestSignature(manifestPath, manifestPath+".sig", key)
	case "service-status":
		path := ""
		for _, arg := range args[1:] {
			if len(arg) > 7 && arg[:7] == "--path=" {
				path = arg[7:]
			}
		}
		if path == "" {
			binary, err := os.Executable()
			if err != nil {
				return err
			}
			path, err = service.DefaultPath(binary)
			if err != nil {
				return err
			}
		}
		status, err := service.Inspect(path)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(status)
	case "service-uninstall":
		path := ""
		apply := false
		for _, arg := range args[1:] {
			if arg == "--apply" {
				apply = true
			}
			if len(arg) > 7 && arg[:7] == "--path=" {
				path = arg[7:]
			}
		}
		binary, err := os.Executable()
		if err != nil {
			return err
		}
		if path == "" {
			path, err = service.DefaultPath(binary)
			if err != nil {
				return err
			}
		}
		if apply {
			status, err := service.Inspect(path)
			if err != nil {
				return err
			}
			if !status.Present || !status.Owned {
				return fmt.Errorf("refusing to unregister unowned service descriptor")
			}
			d, err := service.Generate(binary)
			if err != nil {
				return err
			}
			if err := service.ApplyUnregistration(context.Background(), service.OSCommandRunner{}, d.Platform, path); err != nil {
				return err
			}
		}
		return service.Uninstall(path, !apply)
	case "help":
		fmt.Println("arg-luna commands: serve, doctor, status, sync-antigravity, mcp, install-plugin, service-descriptor, service-install, service-status, service-uninstall, release-manifest, release-verify, release-metadata, release-sign, release-sign-verify, version")
		return nil
	default:
		return fmt.Errorf("unknown command %q (use serve, doctor, status, sync-antigravity, version)", cmd)
	}
}
func serve(store *config.Store) error {
	cfg, err := store.Load()
	if err != nil {
		return err
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	r, err := router.New(cfg)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	s := server.New(cfg, r, &telemetry.Store{}, logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() { errCh <- s.ListenAndServe() }()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Shutdown(shutdown)
	case err := <-errCh:
		if errors.Is(err, context.Canceled) || errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
