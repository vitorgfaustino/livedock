package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/livedock/livedock/server/internal/config"
	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/gateway"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
	"github.com/livedock/livedock/server/internal/web"
)

var version = "dev"

func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "--native-ready-check":
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if err := nativeWaitReady(ctx); err != nil {
				fmt.Fprintln(os.Stderr, "The installed Server did not become ready.")
				os.Exit(1)
			}
			return
		case "--native-config-check", "--native-control-check":
			cfg, err := config.Load(version)
			if err != nil || checkNativeConfig(cfg) != nil {
				fmt.Fprintln(os.Stderr, "Native configuration is invalid or uses unsupported paths or endpoints.")
				os.Exit(1)
			}
			if os.Args[1] == "--native-control-check" {
				ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
				defer cancel()
				if nativeWaitControl(ctx, gateway.NewClient(cfg.MediaMTXAPIURL, cfg.MediaMTXAPIUser, cfg.MediaMTXAPIPass)) != nil {
					fmt.Fprintln(os.Stderr, "Authenticated loopback MediaMTX Control API check failed.")
					os.Exit(1)
				}
			}
			return
		case "--healthcheck-server":
			client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}
			resp, err := client.Get("http://127.0.0.1:8080/healthz")
			if err != nil {
				os.Exit(1)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				os.Exit(1)
			}
			return
		case "--healthcheck-gateway":
			conn, err := net.DialTimeout("tcp", "127.0.0.1:9997", 2*time.Second)
			if err != nil {
				os.Exit(1)
			}
			conn.Close()
			return
		}
	}
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-version") {
		fmt.Println(version)
		return
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	configPath, migrateLegacy, skipGatewayCleanup, err := migrationArgs(os.Args[1:])
	if err != nil {
		logger.Error("invalid arguments", "error", err)
		os.Exit(2)
	}
	if configPath != "" {
		if err := applyEnvFile(configPath); err != nil {
			logger.Error("read configuration file", "error", err)
			os.Exit(1)
		}
	}
	if migrateLegacy {
		cfg, err := config.Load(version)
		if err != nil {
			logger.Error("configuration error", "error", err)
			os.Exit(1)
		}
		if err := migrateLegacyIdentity(context.Background(), cfg, logger, skipGatewayCleanup); err != nil {
			logger.Error("legacy identity migration failed", "error", err)
			os.Exit(1)
		}
		return
	}

	cfg, err := config.Load(version)
	if err != nil {
		logger.Error("configuration error", "error", err)
		os.Exit(1)
	}
	var logFile *os.File
	if cfg.LogFile != "" {
		if mkErr := os.MkdirAll(filepath.Dir(cfg.LogFile), 0o750); mkErr == nil {
			if file, openErr := os.OpenFile(cfg.LogFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); openErr == nil {
				logFile = file
				logger = slog.New(slog.NewTextHandler(io.MultiWriter(os.Stdout, file), &slog.HandlerOptions{Level: slog.LevelInfo}))
				slog.SetDefault(logger)
				defer logFile.Close()
			} else {
				logger.Warn("log file unavailable", "path", cfg.LogFile, "error", openErr)
			}
		} else {
			logger.Warn("log directory unavailable", "path", filepath.Dir(cfg.LogFile), "error", mkErr)
		}
	}
	logger.Info("starting LiveDock Server", "version", version, "config", cfg.Redacted())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		logger.Error("database error", "error", err)
		os.Exit(1)
	}
	defer store.Close()
	if err := store.ResetMediaGrants(ctx); err != nil {
		logger.Error("could not retire previous web playback grants")
		os.Exit(1)
	}

	cipher, err := security.LoadCipher(cfg.MasterKeyPath)
	if err != nil {
		logger.Error("master key error", "error", err)
		os.Exit(1)
	}

	client := gateway.NewClient(cfg.MediaMTXAPIURL, cfg.MediaMTXAPIUser, cfg.MediaMTXAPIPass)
	origins, err := security.NewOriginValidator(cfg.AllowedOriginCIDRs, cfg.DeniedOriginCIDRs...)
	if err != nil {
		logger.Error("origin policy error", "error", err)
		os.Exit(1)
	}
	reconciler := gateway.NewReconciler(store, client, cipher, logger, origins)
	webServer, err := web.New(cfg, store, cipher, client, reconciler, logger)
	if err != nil {
		logger.Error("web initialization error", "error", err)
		os.Exit(1)
	}
	if err := webServer.EnsureBootstrap(ctx); err != nil {
		logger.Error("bootstrap error", "error", err)
		os.Exit(1)
	}

	listener, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		logger.Error("listen error", "error", err)
		os.Exit(1)
	}
	httpServer := &http.Server{
		Handler:           webServer.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	reconciled := make(chan struct{})
	go func() {
		defer close(reconciled)
		reconciler.Run(ctx)
	}()
	go func() {
		logger.Info("http server listening", "address", cfg.ListenAddr)
		if err := httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server stopped", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("http shutdown", "error", err)
	}
	<-reconciled
	logger.Info("LiveDock Server stopped")
}

func nativeWaitControl(ctx context.Context, client *gateway.Client) error {
	for {
		attempt, cancel := context.WithTimeout(ctx, time.Second)
		err := client.Ping(attempt)
		cancel()
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func nativeWaitReady(ctx context.Context) error {
	client := &http.Client{Timeout: time.Second, Transport: &http.Transport{}}
	for {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:8080/healthz", nil)
		if err != nil {
			return err
		}
		response, err := client.Do(request)
		if err == nil {
			var health struct {
				Status  string `json:"status"`
				Version string `json:"version"`
			}
			readErr := json.NewDecoder(io.LimitReader(response.Body, 4096)).Decode(&health)
			response.Body.Close()
			if response.StatusCode == http.StatusOK && readErr == nil && health.Status == "ok" && health.Version == version {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func checkNativeConfig(cfg config.Config) error {
	if cfg.DatabasePath != "/var/lib/livedock/livedock.db" ||
		cfg.UpdatesDir != "/var/lib/livedock/updates" || cfg.MasterKeyPath != "/etc/livedock/master.key" ||
		cfg.MediaMTXAPIURL != "http://127.0.0.1:9997" || cfg.MediaMTXAPIUser == "" || cfg.MediaMTXAPIPass == "" ||
		(cfg.ListenAddr != "127.0.0.1:8080" && cfg.ListenAddr != "0.0.0.0:8080" && cfg.ListenAddr != ":8080") {
		return errors.New("unsupported native configuration")
	}
	if _, err := security.LoadCipher(cfg.MasterKeyPath); err != nil {
		return err
	}
	_, err := security.NewOriginValidator(cfg.AllowedOriginCIDRs, cfg.DeniedOriginCIDRs...)
	return err
}

// migrationArgs accepts only the explicit offline migration invocation. The
// normal server and healthcheck modes keep their existing argument contract.
func migrationArgs(args []string) (configPath string, migrate, skipGatewayCleanup bool, err error) {
	for len(args) > 0 {
		switch args[0] {
		case "--config":
			if len(args) < 2 || args[1] == "" {
				return "", false, false, errors.New("--config requires a path")
			}
			configPath = args[1]
			args = args[2:]
		case "--migrate-legacy-identity":
			migrate = true
			args = args[1:]
		case "--skip-gateway-cleanup":
			skipGatewayCleanup = true
			args = args[1:]
		default:
			return "", false, false, fmt.Errorf("unknown argument: %s", args[0])
		}
	}
	if migrate && configPath == "" {
		return "", false, false, errors.New("--migrate-legacy-identity requires --config")
	}
	if !migrate && (configPath != "" || skipGatewayCleanup) {
		return "", false, false, errors.New("--config and --skip-gateway-cleanup require --migrate-legacy-identity")
	}
	return configPath, migrate, skipGatewayCleanup, nil
}

// applyEnvFile loads KEY=VALUE lines without evaluating shell syntax. Values are
// taken literally; this keeps operator-provided secrets out of the shell.
func applyEnvFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	for lineNumber, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return fmt.Errorf("invalid line %d in %s", lineNumber+1, path)
		}
		if err := os.Setenv(key, strings.TrimSpace(value)); err != nil {
			return err
		}
	}
	return nil
}

func migrateLegacyIdentity(ctx context.Context, cfg config.Config, logger *slog.Logger, skipGatewayCleanup bool) error {
	store, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer store.Close()

	if err := verifyDatabase(ctx, store, logger, "before migration"); err != nil {
		return err
	}
	cipher, err := security.LoadCipher(cfg.MasterKeyPath)
	if err != nil {
		return fmt.Errorf("load master key: %w", err)
	}
	streams, err := verifyEncryptedSources(ctx, store, cipher)
	if err != nil {
		return err
	}
	cameras, err := store.ListCameras(ctx)
	if err != nil {
		return fmt.Errorf("list cameras: %w", err)
	}
	legacyPaths := make([]string, 0, len(cameras))
	for _, camera := range cameras {
		if strings.HasPrefix(camera.Path, "camdeck-") {
			legacyPaths = append(legacyPaths, camera.Path)
		}
	}
	moved, err := store.MigrateCameraPaths(ctx, "camdeck-", "livedock-")
	if err != nil {
		return fmt.Errorf("migrate camera paths: %w", err)
	}
	if err := verifyDatabase(ctx, store, logger, "after migration"); err != nil {
		return err
	}

	cleanupErrors := 0
	if skipGatewayCleanup {
		if len(legacyPaths) > 0 {
			logger.Info("gateway cleanup skipped; old dynamic paths disappear when MediaMTX restarts", "paths", len(legacyPaths))
		}
	} else if len(legacyPaths) > 0 {
		client := gateway.NewClient(cfg.MediaMTXAPIURL, cfg.MediaMTXAPIUser, cfg.MediaMTXAPIPass)
		for _, legacyPath := range legacyPaths {
			for _, path := range []string{legacyPath, legacyPath + "-sub"} {
				cleanupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
				err := client.DeletePath(cleanupCtx, path)
				cancel()
				if err != nil && !errors.Is(err, gateway.ErrNotFound) {
					cleanupErrors++
					logger.Warn("legacy gateway path cleanup failed", "path", path, "error", err)
				}
			}
		}
	}
	logger.Info("legacy identity migration complete",
		"cameras", len(cameras), "streams_verified", streams, "paths_rewritten", len(moved),
		"gateway_cleanup_errors", cleanupErrors)
	if cleanupErrors > 0 {
		logger.Warn("remove the remaining legacy gateway paths manually before starting the service")
	}
	return nil
}

func verifyDatabase(ctx context.Context, store *database.Store, logger *slog.Logger, stage string) error {
	result, err := store.IntegrityCheck(ctx)
	if err != nil {
		return fmt.Errorf("%s integrity check: %w", stage, err)
	}
	if result != "ok" {
		return fmt.Errorf("%s integrity check: %s", stage, result)
	}
	logger.Info("database integrity check passed", "stage", stage)
	return nil
}

func verifyEncryptedSources(ctx context.Context, store *database.Store, cipher *security.Cipher) (int, error) {
	items, err := store.ListCamerasWithStreams(ctx)
	if err != nil {
		return 0, fmt.Errorf("list encrypted streams: %w", err)
	}
	verified := 0
	for _, item := range items {
		for _, stream := range []*model.EncryptedStream{item.Main, item.Sub} {
			if stream == nil {
				continue
			}
			prefix := ""
			if stream.Role == model.StreamSub {
				prefix = "sub_"
			}
			if _, err := cipher.OpenSource(stream.URL, item.Camera.ID, prefix+"url"); err != nil {
				return verified, fmt.Errorf("decrypt camera %s %s URL: %w", item.Camera.ID, stream.Role, err)
			}
			for _, field := range []struct {
				name  string
				value []byte
			}{{"username", stream.Username}, {"password", stream.Password}} {
				if len(field.value) == 0 {
					continue
				}
				if _, err := cipher.OpenSource(field.value, item.Camera.ID, prefix+field.name); err != nil {
					return verified, fmt.Errorf("decrypt camera %s %s %s: %w", item.Camera.ID, stream.Role, field.name, err)
				}
			}
			verified++
		}
	}
	return verified, nil
}
