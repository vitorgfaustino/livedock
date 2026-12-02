package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/livedock/livedock/server/internal/watchdog"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		runService()
		return
	}
	switch os.Args[1] {
	case "run":
		runService()
	case "init":
		cfg := mustConfig()
		if err := watchdog.InitState(cfg, version); err != nil {
			fatal(err)
		}
		fmt.Println("watchdog state initialized")
	case "guard-start":
		cfg := mustConfig()
		if err := watchdog.GuardStart(cfg); err != nil {
			fatal(err)
		}
	case "apply-stop":
		cfg := mustConfig()
		if err := watchdog.ApplyStopRequest(cfg); err != nil {
			fatal(err)
		}
	case "status":
		statusCommand()
	case "ready":
		if len(os.Args) != 3 || (os.Args[2] != "clear" && os.Args[2] != "contained") {
			fatal(errors.New("usage: livedock-watchdog ready clear|contained"))
		}
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		if err := watchdog.WaitReady(ctx, mustConfig(), os.Args[2]); err != nil {
			fatal(err)
		}
	case "resume":
		resumeCommand()
	case "version", "--version":
		fmt.Println(version)
	default:
		fatal(errors.New("usage: livedock-watchdog [run|init|guard-start|apply-stop|status|ready|resume|version]"))
	}
}

func mustConfig() watchdog.Config {
	cfg, err := watchdog.LoadConfig()
	if err != nil {
		fatal(err)
	}
	return cfg
}

func runService() {
	cfg := mustConfig()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	hostID, err := watchdog.HostID()
	if err != nil {
		fatal(err)
	}
	dbReader, openErr := watchdog.OpenReaderWithRetry(ctx, cfg, 10*time.Second)
	var startupErr error
	var reader watchdog.Reader = watchdog.FailingReader(openErr)
	if openErr == nil {
		checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		startupErr = dbReader.Check(checkCtx)
		cancel()
		reader = dbReader
		defer dbReader.Close()
	} else {
		startupErr = openErr
	}
	engine := watchdog.NewEngine(watchdog.Options{
		Config: cfg, HostID: hostID, Reader: reader, Commander: watchdog.LocalCommander{Config: cfg},
		Logger: logger, StartupDBError: startupErr,
	})
	if err := engine.Run(ctx); err != nil {
		fatal(err)
	}
}

func statusCommand() {
	args := flag.NewFlagSet("status", flag.ExitOnError)
	jsonOutput := args.Bool("json", true, "print JSON")
	_ = args.Parse(os.Args[2:])
	cfg := mustConfig()
	status, err := cfg.LoadStatus()
	if err != nil {
		if os.Geteuid() == 0 {
			summary, stateErr := watchdog.StateSummary(cfg)
			if stateErr != nil {
				fatal(fmt.Errorf("watchdog status unavailable: %w", err))
			}
			writeJSON(map[string]any{"status": "unavailable", "state": summary})
			return
		}
		fatal(fmt.Errorf("watchdog status unavailable: %w", err))
	}
	payload := map[string]any{"status": status}
	if os.Geteuid() == 0 {
		if summary, stateErr := watchdog.StateSummary(cfg); stateErr == nil {
			payload["state"] = summary
		}
	}
	if *jsonOutput {
		writeJSON(payload)
		return
	}
	fmt.Printf("watchdog=%s mode=%s tolerance=%ds critical=%d routine=%d last_check=%s error=%s\n",
		status.Watchdog, status.Mode, status.ToleranceSeconds, status.CriticalPending,
		status.RoutinePending, status.LastCheck.Format(time.RFC3339), status.LastError)
}

func resumeCommand() {
	args := flag.NewFlagSet("resume", flag.ExitOnError)
	confirm := args.Bool("confirm", false, "confirm manual media resume")
	recoverState := args.Bool("recover", false, "recover missing or corrupt watchdog state after manual verification")
	reason := args.String("reason", "", "operator reason recorded in the journal")
	_ = args.Parse(os.Args[2:])
	cfg := mustConfig()
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	release, err := watchdog.LockMaintenance()
	if err != nil {
		fatal(err)
	}
	defer release()
	if err := watchdog.Resume(ctx, cfg, *confirm, *recoverState, *reason, os.Stdout); err != nil {
		fatal(err)
	}
}

func writeJSON(value any) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(true)
	if err := encoder.Encode(value); err != nil {
		fatal(err)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "livedock-watchdog:", err)
	os.Exit(1)
}
