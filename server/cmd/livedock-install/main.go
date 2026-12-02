// Command livedock-install prepares a first native installation from an
// independently authenticated bootstrap directory.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/livedock/livedock/server/internal/releaseauth"
)

var version = "development"

const usage = `Usage:
  livedock-install --check
  livedock-install --local RELEASE_SET [--dry-run]
  livedock-install --release VERSION [--mirror HTTPS_DIRECTORY] [--private] [--dry-run]
  livedock-install --help | --version

No arguments display this help. --check inspects the local host without a
download. --dry-run also verifies the selected set and displays the plan.
--release selects an explicit official stable or numbered Beta version.
--private reads a read-only download token from the terminal without echo.
Existing installations use livedock-update or the native recovery guide.
`

func main() {
	opts, err := parseOptions(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		fmt.Print(usage)
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(2)
	}
	if opts.version {
		fmt.Println(version)
		return
	}
	if err := run(opts); err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
}

type options struct {
	local, release, mirror string
	check, dryRun, private bool
	version                bool
}

func parseOptions(args []string) (options, error) {
	var opts options
	if len(args) == 0 {
		return opts, flag.ErrHelp
	}
	flags := flag.NewFlagSet("livedock-install", flag.ContinueOnError)
	flags.Usage = func() {}
	flags.StringVar(&opts.local, "local", "", "")
	flags.StringVar(&opts.release, "release", "", "")
	flags.StringVar(&opts.mirror, "mirror", "", "")
	flags.BoolVar(&opts.private, "private", false, "")
	flags.BoolVar(&opts.check, "check", false, "")
	flags.BoolVar(&opts.dryRun, "dry-run", false, "")
	flags.BoolVar(&opts.version, "version", false, "")
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if flags.NArg() != 0 || ((opts.version || opts.check) && flags.NFlag() != 1) {
		return opts, errors.New("invalid command combination; see --help")
	}
	if opts.version || opts.check {
		return opts, nil
	}
	if (opts.local == "") == (opts.release == "") || (opts.local != "" && (opts.mirror != "" || opts.private)) {
		return opts, errors.New("select exactly one of --local or --release; see --help")
	}
	if opts.release != "" && !releaseauth.IsOfficialVersion(opts.release) {
		return opts, errors.New("--release requires an explicit stable or numbered Beta version")
	}
	return opts, nil
}

type bootstrap struct {
	wrapper, verifier, key, id, pin, revoked string
}

func loadBootstrap() (bootstrap, error) {
	var kit bootstrap
	exe, err := os.Executable()
	if err != nil {
		return kit, err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return kit, err
	}
	dir := filepath.Dir(exe)
	trust := filepath.Join(dir, "trust")
	keys := filepath.Join(trust, "server-release-keys")
	pubs, err := filepath.Glob(filepath.Join(keys, "*.pub"))
	if err != nil || len(pubs) != 1 {
		return kit, errors.New("the independently authenticated bootstrap requires exactly one Server public key")
	}
	kit = bootstrap{
		wrapper:  filepath.Join(dir, "install-release.sh"),
		verifier: filepath.Join(dir, "livedock-verify-release"),
		key:      pubs[0], id: strings.TrimSuffix(filepath.Base(pubs[0]), ".pub"),
		pin:     filepath.Join(trust, "server-release-key.sha256"),
		revoked: filepath.Join(trust, "revoked-keys.txt"),
	}
	for _, name := range []string{exe, kit.wrapper, filepath.Join(dir, "release-verify.sh"), kit.verifier, kit.key, kit.pin, kit.revoked} {
		if !protectedPath(name, false) {
			return kit, errors.New("use a complete, independently authenticated bootstrap in a root-owned, protected directory")
		}
	}
	return kit, nil
}

func protectedPath(name string, directory bool) bool {
	if !filepath.IsAbs(name) {
		return false
	}
	for {
		info, err := os.Lstat(name)
		if err != nil || info.Sys().(*syscall.Stat_t).Uid != 0 || info.Mode().Perm()&0o022 != 0 {
			return false
		}
		if directory {
			if !info.IsDir() {
				return false
			}
		} else if !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 {
			return false
		}
		parent := filepath.Dir(name)
		if parent == name {
			return true
		}
		name, directory = parent, true
	}
}

func run(opts options) error {
	if runtime.GOOS != "linux" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") || os.Geteuid() != 0 {
		return errors.New("run the authenticated bootstrap as root on Linux AMD64 or ARM64")
	}
	kit, err := loadBootstrap()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	if opts.check {
		return kit.native(ctx, "--bootstrap-host")
	}

	set := opts.local
	if set != "" {
		set, err = filepath.Abs(set)
		if err != nil {
			return err
		}
	} else {
		if err := kit.native(ctx, "--bootstrap-host"); err != nil {
			return err
		}
		if !protectedPath("/var/lib", true) {
			return errors.New("unsafe download staging parent")
		}
		set, err = os.MkdirTemp("/var/lib", ".livedock-download.")
		if err != nil {
			return err
		}
		defer os.RemoveAll(set)
		if err := downloadRelease(ctx, opts, kit, set); err != nil {
			return err
		}
	}
	action := "--bootstrap-install"
	if opts.dryRun {
		action = "--bootstrap-check"
	}
	if err := kit.native(ctx, action, set, "--verifier", kit.verifier, "--trusted-key", kit.key,
		"--key-id", kit.id, "--key-pin", kit.pin, "--revoked-keys-file", kit.revoked); err != nil {
		return err
	}
	if !opts.dryRun {
		fmt.Println("First access: establish an SSH tunnel with a verified host key from your workstation.")
		fmt.Println("  ssh -o StrictHostKeyChecking=yes -o ExitOnForwardFailure=yes -N -L 127.0.0.1:8080:127.0.0.1:8080 user@server")
		fmt.Println("Open http://127.0.0.1:8080/setup in a compatible browser. Read /var/lib/livedock/setup-token privately on the host.")
		fmt.Println("Maintenance:")
		fmt.Println("  systemctl status livedock-server mediamtx livedock-watchdog")
		fmt.Println("  livedock-update check /path/to/release-set")
		fmt.Println("  livedock-backup create")
	}
	return nil
}

func (kit bootstrap) native(ctx context.Context, args ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	command := exec.Command("/bin/bash", append([]string{kit.wrapper}, args...)...)
	command.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Start(); err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = command.Process.Signal(syscall.SIGTERM) })
	defer stop()
	if err := command.Wait(); err != nil {
		return fmt.Errorf("native installer stopped: %w", err)
	}
	return nil
}
