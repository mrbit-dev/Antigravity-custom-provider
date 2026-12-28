package main

import (
	"arg-luna/internal/antigravity"
	"arg-luna/internal/auth"
	"arg-luna/internal/buildinfo"
	"arg-luna/internal/config"
	"arg-luna/internal/discovery"
	"arg-luna/internal/mcp"
	"arg-luna/internal/plugin"
	"arg-luna/internal/presets"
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
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
)

var version = "0.1.0"

func effectiveVersion() string {
	if version != "" && version != "0.1.0" {
		return version
	}
	return buildinfo.Version
}

func main() {
	buildinfo.Version = effectiveVersion()
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "arg-luna:", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	buildinfo.Version = effectiveVersion()
	cmd := "doctor"
	if len(args) > 0 {
		cmd = args[0]
	}
	store := config.NewStore("")
	switch cmd {
	case "version":
		fmt.Println(effectiveVersion())
		return nil
	case "doctor", "status":
		c, err := store.Load()
		if err != nil {
			return err
		}
		if cmd == "doctor" {
			return runDoctor(store, c)
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"config": store.Path(), "server": c.Server, "providers": len(c.Providers)})
	case "verify":
		return runVerify(store)
	case "install":
		return runInstall(args[1:], store)
	case "uninstall":
		return runUninstall(args[1:], store)
	case "agy":
		return runAgy(args[1:], store)
	case "serve":
		return serve(store)
	case "presets":
		return runPresets(args[1:])
	case "detect-local":
		return runDetectLocal(args[1:], store)
	case "desktop-hook":
		return runDesktopHook(store)
	case "sync-antigravity":
		return runSyncAntigravity(args[1:], store)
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
			switch {
			case isHelpFlag(arg):
				fmt.Println("usage: arg-luna install-plugin [--apply] [--path=DIR]")
				return nil
			case arg == "--apply":
				dry = false
			case strings.HasPrefix(arg, "--path="):
				root = strings.TrimPrefix(arg, "--path=")
			default:
				return fmt.Errorf("install-plugin: unknown flag %q (use --help)", arg)
			}
		}
		customRoot := root != ""
		if root == "" {
			root = plugin.DefaultInstallPath()
		}
		res, err := plugin.Install(root, dry)
		if err != nil {
			return err
		}
		if !dry && !customRoot {
			if _, regErr := plugin.RegisterInAntigravityConfig("", true, false); regErr != nil {
				return regErr
			}
		}
		return json.NewEncoder(os.Stdout).Encode(res)
	case "plugin-status":
		root := ""
		for _, arg := range args[1:] {
			switch {
			case isHelpFlag(arg):
				fmt.Println("usage: arg-luna plugin-status [--path=DIR]")
				return nil
			case strings.HasPrefix(arg, "--path="):
				root = strings.TrimPrefix(arg, "--path=")
			default:
				return fmt.Errorf("plugin-status: unknown flag %q (use --help)", arg)
			}
		}
		if root == "" {
			root = plugin.DefaultInstallPath()
		}
		st, err := plugin.StatusOf(root)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(st)
	case "uninstall-plugin":
		root := ""
		dry := true
		for _, arg := range args[1:] {
			switch {
			case isHelpFlag(arg):
				fmt.Println("usage: arg-luna uninstall-plugin [--apply] [--path=DIR]")
				return nil
			case arg == "--apply":
				dry = false
			case strings.HasPrefix(arg, "--path="):
				root = strings.TrimPrefix(arg, "--path=")
			default:
				return fmt.Errorf("uninstall-plugin: unknown flag %q (use --help)", arg)
			}
		}
		customRoot := root != ""
		if root == "" {
			root = plugin.DefaultInstallPath()
		}
		res, err := plugin.Uninstall(root, dry)
		if err != nil {
			return err
		}
		if !dry && !customRoot {
			_, _ = plugin.RegisterInAntigravityConfig("", false, false)
		}
		return json.NewEncoder(os.Stdout).Encode(res)
	case "accounts":
		return runAccounts(args[1:], store)
	case "chatgpt":
		return runChatGPT(args[1:], store)
	case "update":
		return runUpdate(args[1:])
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
		manifestVersion := effectiveVersion()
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
		manifestVersion := effectiveVersion()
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
	case "help", "-h", "--help", "-help":
		fmt.Println("arg-luna commands: serve, install, uninstall, doctor, verify, agy, status, presets, detect-local, sync-antigravity, desktop-hook, accounts, update, mcp, install-plugin, plugin-status, uninstall-plugin, service-descriptor, service-install, service-status, service-uninstall, release-manifest, release-verify, release-metadata, release-sign, release-sign-verify, version")
		return nil
	default:
		return fmt.Errorf("unknown command %q (use serve, install, uninstall, doctor, verify, agy, status, presets, detect-local, sync-antigravity, desktop-hook, accounts, update, version)", cmd)
	}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func runDoctor(store *config.Store, c config.Config) error {
	modelCount := 0
	for _, p := range c.Providers {
		if !p.Enabled {
			continue
		}
		for _, m := range p.Models {
			if m.Enabled {
				modelCount++
			}
		}
	}
	plugRoot := plugin.DefaultInstallPath()
	plugStat, _ := plugin.StatusOf(plugRoot)
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"ok":               true,
		"config":           store.Path(),
		"providers":        len(c.Providers),
		"models":           modelCount,
		"gatewayReachable": antigravity.GatewayHealthOK(c),
		"winEnv":           antigravity.WindowsUserEnvStatus(),
		"plugin":           plugStat,
		"antigravity": map[string]any{
			"cliExists": fileExists(antigravity.DefaultSettingsPath()),
			"hubExists": fileExists(antigravity.DefaultHubPath()),
			"appExists": fileExists(antigravity.DefaultAppPath()),
			"ideExists": fileExists(antigravity.DefaultIDEPath()),
		},
	})
}

func runVerify(store *config.Store) error {
	c, err := store.Load()
	if err != nil {
		return err
	}
	reachable := antigravity.GatewayHealthOK(c)
	plugStat, plugErr := plugin.StatusOf(plugin.DefaultInstallPath())
	discoveryOK := false
	if reachable {
		host := c.Server.Host
		if host == "" {
			host = "127.0.0.1"
		}
		addr := net.JoinHostPort(host, strconv.Itoa(c.Server.Port))
		client := &http.Client{Timeout: 1500 * time.Millisecond}
		if resp, err := client.Get("http://" + addr + "/v1beta/models"); err == nil {
			_ = resp.Body.Close()
			discoveryOK = resp.StatusCode == http.StatusOK
		}
	}
	ok := err == nil && plugErr == nil && plugStat.Valid && (!reachable || discoveryOK)
	_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
		"ok":               ok,
		"gatewayReachable": reachable,
		"geminiDiscovery":  discoveryOK,
		"pluginValid":      plugErr == nil && plugStat.Valid,
		"winEnv":           antigravity.WindowsUserEnvStatus(),
	})
	if !ok {
		return fmt.Errorf("verification incomplete: gatewayReachable=%v pluginValid=%v", reachable, plugErr == nil && plugStat.Valid)
	}
	return nil
}

func isHelpFlag(arg string) bool {
	return arg == "-h" || arg == "--help" || arg == "-help"
}

func defaultInstalledBinaryPath() string {
	if runtime.GOOS == "windows" {
		if base := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); base != "" {
			return filepath.Join(base, "arg-luna", "bin", "arg-luna.exe")
		}
		return ""
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".local", "bin", "arg-luna")
	}
	return ""
}

func resolveInstallBinary(override, servicePath string, dry bool) (string, error) {
	if strings.TrimSpace(override) != "" {
		return override, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	isTempGoBuild := strings.Contains(strings.ToLower(filepath.ToSlash(exe)), "/go-build")
	if isTempGoBuild && !dry && servicePath == "" {
		if perm := defaultInstalledBinaryPath(); perm != "" {
			if st, statErr := os.Stat(perm); statErr == nil && !st.IsDir() {
				return perm, nil
			}
		}
		return "", fmt.Errorf("install cannot register temporary go-build binary %q; run .\\install.ps1 -Sync (or build arg-luna first) or pass --binary=PATH", exe)
	}
	return exe, nil
}

func runInstall(args []string, store *config.Store) error {
	syncFlag := true
	dry := false
	noStart := false
	servicePath := ""
	pluginPath := ""
	binaryPath := ""
	unlockOrchestrator := false
	gatewayMode := false
	for _, arg := range args {
		switch {
		case isHelpFlag(arg):
			fmt.Println("usage: arg-luna install [--sync|--no-sync] [--dry-run] [--no-start] [--unlock-orchestrator] [--gateway-mode] [--binary=PATH] [--service-path=PATH] [--plugin-path=PATH]")
			return nil
		case arg == "--sync":
			syncFlag = true
		case arg == "--no-sync", arg == "--sync=false":
			syncFlag = false
		case arg == "--dry-run":
			dry = true
		case arg == "--no-start":
			noStart = true
		case arg == "--unlock-orchestrator", arg == "--unlock-orchestrator=true":
			unlockOrchestrator = true
		case arg == "--gateway-mode", arg == "--gateway-mode=true":
			gatewayMode = true
		case strings.HasPrefix(arg, "--service-path="):
			servicePath = strings.TrimPrefix(arg, "--service-path=")
		case strings.HasPrefix(arg, "--plugin-path="):
			pluginPath = strings.TrimPrefix(arg, "--plugin-path=")
		case strings.HasPrefix(arg, "--binary="):
			binaryPath = strings.TrimPrefix(arg, "--binary=")
		default:
			return fmt.Errorf("install: unknown flag %q (use --help)", arg)
		}
	}
	c, err := store.Load()
	if err != nil {
		return err
	}
	cfgDirty := false
	if unlockOrchestrator && !c.Antigravity.UnlockOrchestrator {
		c.Antigravity.UnlockOrchestrator = true
		cfgDirty = true
	}
	if gatewayMode && !c.Antigravity.GatewayMode {
		c.Antigravity.GatewayMode = true
		cfgDirty = true
	}
	if cfgDirty && !dry {
		if err := store.Save(c); err != nil {
			return err
		}
	}
	exe, err := resolveInstallBinary(binaryPath, servicePath, dry)
	if err != nil {
		return err
	}
	if !dry {
		wantDisabled := !syncFlag
		if c.Antigravity.IntegrationDisabled != wantDisabled {
			c.Antigravity.IntegrationDisabled = wantDisabled
			_ = store.Save(c)
		}
	}
	listenAddr := net.JoinHostPort(c.Server.Host, strconv.Itoa(c.Server.Port))
	svcDesc, err := service.InstallUserService(exe, servicePath, dry, !noStart, listenAddr)
	if err != nil {
		return err
	}

	var syncRes *antigravity.MultiSyncResult
	if syncFlag {
		sr, err := antigravity.SyncTargets(c, antigravity.MultiSyncOptions{Target: "all", DryRun: dry, Backup: true})
		if err != nil {
			return err
		}
		syncRes = &sr
	}

	customPlug := pluginPath != ""
	if pluginPath == "" {
		pluginPath = plugin.DefaultInstallPath()
	}
	var plugRes plugin.Result
	if dry || syncFlag || customPlug {
		plugRes, err = plugin.Install(pluginPath, dry)
		if err != nil {
			return err
		}
	}
	regChanged := false
	if !dry && syncFlag && !customPlug {
		regChanged, err = plugin.RegisterInAntigravityConfig("", true, false)
		if err != nil {
			return err
		}
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"ok":               true,
		"dryRun":           dry,
		"service":          svcDesc,
		"sync":             syncRes,
		"plugin":           plugRes,
		"pluginRegistered": regChanged,
	})
}

func runUninstall(args []string, store *config.Store) error {
	apply := false
	purge := false
	servicePath := ""
	pluginPath := ""
	for _, arg := range args {
		switch {
		case isHelpFlag(arg):
			fmt.Println("usage: arg-luna uninstall [--apply] [--purge] [--service-path=PATH] [--plugin-path=PATH]")
			return nil
		case arg == "--apply":
			apply = true
		case arg == "--purge":
			purge = true
		case strings.HasPrefix(arg, "--service-path="):
			servicePath = strings.TrimPrefix(arg, "--service-path=")
		case strings.HasPrefix(arg, "--plugin-path="):
			pluginPath = strings.TrimPrefix(arg, "--plugin-path=")
		default:
			return fmt.Errorf("uninstall: unknown flag %q (use --help)", arg)
		}
	}
	c, err := store.Load()
	if err != nil {
		return err
	}
	dry := !apply
	svcPath, svcErr := service.UninstallUserService(servicePath, dry)
	syncRes, syncErr := antigravity.SyncTargets(c, antigravity.MultiSyncOptions{Target: "all", DryRun: dry, Remove: true})
	customPlug := pluginPath != ""
	if pluginPath == "" {
		pluginPath = plugin.DefaultInstallPath()
	}
	_, plugErr := plugin.Uninstall(pluginPath, dry)
	regChanged := false
	if !customPlug {
		regChanged, _ = plugin.RegisterInAntigravityConfig("", false, dry)
	}
	if purge && !dry {
		_ = os.Remove(store.Path())
	} else if !dry && !c.Antigravity.IntegrationDisabled {
		c.Antigravity.IntegrationDisabled = true
		_ = store.Save(c)
	}
	if svcErr != nil {
		return svcErr
	}
	if syncErr != nil {
		return syncErr
	}
	if plugErr != nil && !os.IsNotExist(plugErr) {
		return plugErr
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"ok":             true,
		"dryRun":         dry,
		"serviceRemoved": svcPath,
		"sync":           syncRes,
		"pluginRemoved":  pluginPath,
		"unregistered":   regChanged,
		"purgedConfig":   purge && !dry,
	})
}

func runAgy(args []string, store *config.Store) error {
	c, err := store.Load()
	if err != nil {
		return err
	}
	agyBin, err := exec.LookPath("agy")
	if err != nil {
		return fmt.Errorf("agy executable not found on PATH: %w", err)
	}
	host := c.Server.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := c.Server.Port
	if port == 0 {
		port = 24180
	}
	endpoint := "http://" + net.JoinHostPort(host, strconv.Itoa(port))
	cmd := exec.Command(agyBin, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	env := append([]string{}, os.Environ()...)
	env = append(env,
		"CLOUD_CODE_URL="+endpoint,
		"GOOGLE_GEMINI_BASE_URL="+endpoint,
		"GEMINI_API_BASE_URL="+endpoint,
		"AICODE_ENDPOINT_URL="+endpoint,
	)
	if os.Getenv("GEMINI_API_KEY") == "" {
		env = append(env, "GEMINI_API_KEY=arg-luna-local")
	}
	cmd.Env = env
	return cmd.Run()
}

func runChatGPT(args []string, store *config.Store) error {
	if len(args) == 0 || isHelpFlag(args[0]) {
		fmt.Println("usage: arg-luna chatgpt login [--no-browser]")
		return nil
	}
	if args[0] != "login" {
		return fmt.Errorf("chatgpt: unknown subcommand %q (use login)", args[0])
	}
	openBrowser := true
	for _, arg := range args[1:] {
		switch {
		case isHelpFlag(arg):
			fmt.Println("usage: arg-luna chatgpt login [--no-browser]")
			return nil
		case arg == "--no-browser":
			openBrowser = false
		default:
			return fmt.Errorf("chatgpt login: unknown flag %q (use --help)", arg)
		}
	}
	authCfg := auth.DefaultChatGPTAuthConfig()
	pkce, err := auth.NewPKCE()
	if err != nil {
		return err
	}
	authURL, err := auth.ChatGPTAuthorizeURL(authCfg, pkce)
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Open this URL to sign in with ChatGPT:")
	fmt.Fprintln(os.Stderr, authURL)
	if openBrowser {
		_ = auth.OpenBrowser(authURL)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	cb, err := auth.WaitForCallback(ctx, authCfg.RedirectURI, pkce.State, 3*time.Minute)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	tok, err := auth.ExchangeCode(ctx, client, authCfg.TokenURL, authCfg.ClientID, authCfg.RedirectURI, cb.Code, pkce)
	if err != nil {
		return err
	}
	c, err := store.Load()
	if err != nil {
		return err
	}
	fetchedModels, _ := auth.FetchChatGPTModels(ctx, client, authCfg.ProviderBaseURL, tok)
	next, meta, email, _, plan := auth.ApplyChatGPTLoginConfig(c, authCfg, tok, fetchedModels...)
	var tokenStore auth.TokenStore
	if next.Accounts.StorageBackend != "memory" {
		if st, stErr := auth.OpenDefaultTokenStore(filepath.Dir(store.Path()), next.Accounts.StorageBackend); stErr == nil {
			tokenStore = st
		}
	}
	mgr := auth.NewManager(tokenStore, time.Duration(next.Accounts.CooldownSec)*time.Second)
	mgr.SyncFromConfig(ctx, next.Accounts)
	if err := mgr.AddAccount(ctx, meta, tok); err != nil {
		return err
	}
	if err := next.Validate(); err != nil {
		return err
	}
	if err := store.Save(next); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"ok":        true,
		"accountId": meta.ID,
		"email":     email,
		"plan":      plan,
		"provider":  "chatgpt",
	})
}

func runAccounts(args []string, store *config.Store) error {
	sub := "status"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		args = args[1:]
	}
	cfg, err := store.Load()
	if err != nil {
		return err
	}
	var tokenStore auth.TokenStore
	if cfg.Accounts.StorageBackend != "memory" {
		if st, stErr := auth.OpenDefaultTokenStore(filepath.Dir(store.Path()), cfg.Accounts.StorageBackend); stErr == nil {
			tokenStore = st
		}
	}
	mgr := auth.NewManager(tokenStore, time.Duration(cfg.Accounts.CooldownSec)*time.Second)
	mgr.SyncFromConfig(context.Background(), cfg.Accounts)

	flagVal := func(name string) string {
		prefix := "--" + name + "="
		for _, a := range args {
			if strings.HasPrefix(a, prefix) {
				return strings.TrimPrefix(a, prefix)
			}
		}
		return ""
	}

	switch sub {
	case "status", "list":
		strat, sticky := mgr.Pool().Strategy()
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"strategy":    strat,
			"stickySec":   int(sticky.Seconds()),
			"cooldownSec": cfg.Accounts.CooldownSec,
			"accounts":    mgr.Pool().Snapshot(),
		})
	case "add", "import":
		id := strings.TrimSpace(flagVal("id"))
		prov := strings.TrimSpace(flagVal("provider"))
		if id == "" || prov == "" {
			return fmt.Errorf("--id=... and --provider=... are required")
		}
		prio, _ := strconv.Atoi(flagVal("priority"))
		meta := config.AccountMetadata{
			ID:            id,
			Provider:      prov,
			Label:         strings.TrimSpace(flagVal("label")),
			Email:         strings.TrimSpace(flagVal("email")),
			Plan:          strings.TrimSpace(flagVal("plan")),
			Priority:      prio,
			Enabled:       true,
			TokenEnv:      strings.TrimSpace(flagVal("token-env")),
			TokenStoreKey: id,
		}
		var tok auth.Token
		if sub == "import" {
			imported, impErr := auth.ImportAuthJSON(flagVal("file"))
			if impErr != nil {
				return impErr
			}
			tok = imported
		} else {
			tok = auth.Token{
				AccessToken:  strings.TrimSpace(flagVal("access-token")),
				RefreshToken: strings.TrimSpace(flagVal("refresh-token")),
			}
		}
		if err := mgr.AddAccount(context.Background(), meta, tok); err != nil {
			return err
		}
		replaced := false
		for i, a := range cfg.Accounts.Accounts {
			if a.ID == meta.ID {
				cfg.Accounts.Accounts[i] = meta
				replaced = true
				break
			}
		}
		if !replaced {
			cfg.Accounts.Accounts = append(cfg.Accounts.Accounts, meta)
		}
		cfg = cfg.Normalize()
		if err := store.Save(cfg); err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": true, "accounts": mgr.Pool().Snapshot()})
	case "strategy":
		if st := flagVal("strategy"); st != "" {
			cfg.Accounts.Strategy = st
		}
		if v := flagVal("sticky"); v != "" {
			if n, convErr := strconv.Atoi(v); convErr == nil {
				cfg.Accounts.StickySec = n
			}
		}
		if v := flagVal("cooldown"); v != "" {
			if n, convErr := strconv.Atoi(v); convErr == nil {
				cfg.Accounts.CooldownSec = n
			}
		}
		cfg = cfg.Normalize()
		if err := store.Save(cfg); err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"ok":          true,
			"strategy":    cfg.Accounts.Strategy,
			"stickySec":   cfg.Accounts.StickySec,
			"cooldownSec": cfg.Accounts.CooldownSec,
		})
	case "remove", "delete":
		id := strings.TrimSpace(flagVal("id"))
		if id == "" {
			return fmt.Errorf("--id=... is required")
		}
		mgr.RemoveAccount(context.Background(), id)
		var kept []config.AccountMetadata
		for _, a := range cfg.Accounts.Accounts {
			if a.ID != id {
				kept = append(kept, a)
			}
		}
		cfg.Accounts.Accounts = kept
		if err := store.Save(cfg); err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": true, "deleted": id})
	case "reset":
		mgr.Pool().Reset(strings.TrimSpace(flagVal("id")))
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": true, "accounts": mgr.Pool().Snapshot()})
	default:
		return fmt.Errorf("unknown accounts subcommand %q (use status, add, import, strategy, remove, reset)", sub)
	}
}

func runUpdate(args []string) error {
	repo := ""
	force := false
	for _, a := range args {
		if a == "--force" {
			force = true
		} else if strings.HasPrefix(a, "--repo=") {
			repo = strings.TrimPrefix(a, "--repo=")
		}
	}
	info, err := release.CheckUpdate(context.Background(), release.UpdateCheckOptions{
		Repo:           repo,
		CurrentVersion: effectiveVersion(),
		Force:          force,
	})
	_ = json.NewEncoder(os.Stdout).Encode(info)
	return err
}

func runPresets(args []string) error {
	asJSON := false
	for _, arg := range args {
		if arg == "--json" {
			asJSON = true
		}
	}
	all := presets.All()
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(map[string]any{"presets": all})
	}
	for _, p := range all {
		keyEnv := p.APIKeyEnv
		if keyEnv == "" {
			keyEnv = "-"
		}
		fmt.Printf("%-18s %-18s %-48s %s\n", p.ID, p.API, p.BaseURL, keyEnv)
	}
	return nil
}

func runDetectLocal(args []string, store *config.Store) error {
	add := false
	syncFlag := false
	dryRun := false
	asJSON := false
	target := "all"
	for _, arg := range args {
		switch arg {
		case "--add":
			add = true
		case "--sync":
			syncFlag = true
		case "--dry-run":
			dryRun = true
		case "--json":
			asJSON = true
		default:
			if strings.HasPrefix(arg, "--target=") {
				target = strings.TrimPrefix(arg, "--target=")
			}
		}
	}
	runtimes := discovery.Probe(context.Background(), discovery.DefaultTargets(), nil)
	var providers []string
	for _, rt := range runtimes {
		if rt.Reachable {
			providers = append(providers, rt.BaseURL)
		}
	}
	out := map[string]any{
		"providers": providers,
		"runtimes":  runtimes,
	}

	cfg, err := store.Load()
	if err != nil {
		return err
	}
	if add {
		merged, added := discovery.MergeDetected(cfg, runtimes)
		merged = merged.Normalize()
		if err := merged.Validate(); err != nil {
			return err
		}
		if !dryRun {
			if err := store.Save(merged); err != nil {
				return err
			}
		}
		cfg = merged
		out["added"] = added
		out["dryRun"] = dryRun
	}
	if syncFlag {
		syncRes, err := antigravity.SyncTargets(cfg, antigravity.MultiSyncOptions{
			Target: target,
			DryRun: dryRun,
			Backup: true,
		})
		if err != nil {
			return err
		}
		out["sync"] = syncRes
	}
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(out)
	}
	for _, rt := range runtimes {
		state := "offline"
		if rt.Reachable {
			state = fmt.Sprintf("online (%dms, models=%s)", rt.LatencyMS, strings.Join(rt.Models, ","))
		}
		fmt.Printf("%-10s %-26s %s\n", rt.ID, rt.BaseURL, state)
	}
	return nil
}

func runDesktopHook(store *config.Store) error {
	c, err := store.Load()
	if err != nil {
		return err
	}
	hook, err := antigravity.BuildDesktopHook(c.Server.Host, c.Server.Port)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(hook)
}

func runSyncAntigravity(args []string, store *config.Store) error {
	c, err := store.Load()
	if err != nil {
		return err
	}
	apply := false
	remove := false
	path := ""
	target := ""
	configDirty := false
	for _, arg := range args {
		switch arg {
		case "--apply":
			apply = true
		case "--remove":
			remove = true
		case "--unlock-orchestrator", "--unlock-orchestrator=true":
			c.Antigravity.UnlockOrchestrator = true
			configDirty = true
		case "--unlock-orchestrator=false":
			c.Antigravity.UnlockOrchestrator = false
			configDirty = true
		case "--gateway-mode", "--gateway-mode=true":
			c.Antigravity.GatewayMode = true
			configDirty = true
		case "--gateway-mode=false":
			c.Antigravity.GatewayMode = false
			configDirty = true
		default:
			if strings.HasPrefix(arg, "--path=") {
				path = strings.TrimPrefix(arg, "--path=")
			} else if strings.HasPrefix(arg, "--target=") {
				target = strings.TrimPrefix(arg, "--target=")
			}
		}
	}
	if configDirty && apply {
		if err := store.Save(c); err != nil {
			return err
		}
	}
	if target == "" {
		res, err := antigravity.Sync(c, antigravity.SyncOptions{Path: path, DryRun: !apply, Remove: remove, Backup: true})
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(res)
	}
	opts := antigravity.MultiSyncOptions{
		Target: target,
		DryRun: !apply,
		Remove: remove,
		Backup: true,
	}
	switch strings.ToLower(strings.TrimSpace(target)) {
	case "hub":
		opts.HubPath = path
	case "app":
		opts.AppPath = path
	case "ide":
		opts.IDEPath = path
	case "gateway":
		opts.GatewayPath = path
	default:
		opts.CLIPath = path
	}
	if !opts.DryRun && c.Antigravity.IntegrationDisabled != opts.Remove {
		c.Antigravity.IntegrationDisabled = opts.Remove
		_ = store.Save(c)
	}
	res, err := antigravity.SyncTargets(c, opts)
	if err != nil {
		return err
	}
	if !opts.DryRun && opts.Remove {
		_, _ = service.UninstallUserService("", false)
		_, _ = plugin.Uninstall(plugin.DefaultInstallPath(), false)
		_, _ = plugin.RegisterInAntigravityConfig("", false, false)
	} else if !opts.DryRun && !opts.Remove && (opts.Target == "all" || opts.Target == "app" || opts.Target == "ide") {
		if _, err := plugin.Install(plugin.DefaultInstallPath(), false); err == nil {
			_, _ = plugin.RegisterInAntigravityConfig("", true, false)
		}
		if exe, err := os.Executable(); err == nil && exe != "" {
			_, _ = service.InstallUserService(exe, "", false, false, "")
		}
	}
	return json.NewEncoder(os.Stdout).Encode(res)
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
	logger.Info("arg-luna listening", "addr", fmt.Sprintf("http://%s:%d", cfg.Server.Host, cfg.Server.Port), "studio", fmt.Sprintf("http://%s:%d/studio", cfg.Server.Host, cfg.Server.Port))
	s := server.NewWithStore(cfg, store, r, &telemetry.Store{}, logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	s.SetShutdownFunc(stop)
	var listening atomic.Bool
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.ListenAndServeWithHook(func() {
			listening.Store(true)
			if we := antigravity.EnsureWindowsUserEnv(cfg); we.Error != "" {
				logger.Warn("windows user env activation skipped", "err", we.Error)
			} else if we.Applied {
				logger.Info("windows user env active", "ownedKeys", strings.Join(we.OwnedKeys, ","))
			}
		})
	}()
	select {
	case <-ctx.Done():
		if listening.Load() {
			_ = antigravity.CleanupWindowsUserEnv()
		}
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Shutdown(shutdown)
	case err := <-errCh:
		if listening.Load() {
			_ = antigravity.CleanupWindowsUserEnv()
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
