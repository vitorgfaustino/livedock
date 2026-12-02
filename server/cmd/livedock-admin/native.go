package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/livedock/livedock/server/internal/nativeops"
)

func nativeCommand(args []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	err := runNative(ctx, args)
	if err != nil {
		fail("native maintenance", err)
	}
}

func runNative(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("native maintenance operation required")
	}
	switch args[0] {
	case "replace-link":
		if len(args) == 3 {
			return replaceLink(args[1], args[2])
		}
	case "seal-db":
		if len(args) == 2 {
			return nativeops.SealDatabase(ctx, args[1])
		}
	case "check-db":
		if len(args) == 3 {
			return nativeops.CheckData(ctx, args[1], args[2], false)
		}
	case "checkpoint-create":
		if len(args) == 6 {
			return nativeops.CreateCheckpoint(ctx, args[1], args[2], args[3], args[4], args[5])
		}
	case "checkpoint-verify":
		if len(args) == 4 {
			version, err := nativeops.VerifyCheckpoint(ctx, args[1], args[2], args[3])
			if err == nil {
				fmt.Println(version)
			}
			return err
		}
	case "check-trees":
		if len(args) >= 2 {
			return nativeops.CheckTrees(args[1:])
		}
	case "apk-inspect":
		if len(args) == 3 {
			report, err := nativeops.InspectAPKs(ctx, args[1], args[2])
			if err == nil {
				return json.NewEncoder(os.Stdout).Encode(report)
			}
			return err
		}
	}
	return errors.New("invalid native maintenance arguments")
}

func replaceLink(source, dest string) error {
	info, err := os.Lstat(source)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return errors.New("activation source is not a symbolic link")
	}
	// Rename the link itself even if its relative target only exists at dest.
	return os.Rename(source, dest)
}
