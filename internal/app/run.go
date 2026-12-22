package app

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/steipete/blucli/internal/bluos"
	"github.com/steipete/blucli/internal/config"
	"github.com/steipete/blucli/internal/output"
)

const (
	defaultDiscoveryTimeout = 4 * time.Second
	defaultHTTPTimeout      = 5 * time.Second
)

// flag accepts the next option as a string value. Check the flag prefix
// before parsing so a missing selector cannot swallow a safety flag.
func parseOptions(fs *flag.FlagSet, args []string) bool {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") || arg == "--" || arg == "-" {
			break
		}
		name, value, inline := strings.Cut(strings.TrimLeft(arg, "-"), "=")
		f := fs.Lookup(name)
		if f == nil {
			break
		}
		getter, ok := f.Value.(flag.Getter)
		if !ok {
			break
		}
		switch getter.Get().(type) {
		case bool:
			continue
		case string:
			if !inline {
				i++
				if i == len(args) {
					break
				}
				value = args[i]
			}
			key, _, _ := strings.Cut(value, "=")
			option := strings.HasPrefix(value, "--") || (strings.HasPrefix(key, "-") && fs.Lookup(key[1:]) != nil)
			if strings.TrimSpace(value) == "" || (!inline && option) {
				fmt.Fprintf(fs.Output(), "--%s requires a non-empty value\n", name)
				return false
			}
		default:
			if !inline {
				i++
			}
		}
	}
	return fs.Parse(args) == nil
}

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}

	global := flag.NewFlagSet("blu", flag.ContinueOnError)
	global.SetOutput(stderr)

	var (
		flagDevice     = global.String("device", "", "device id/name/alias (host[:port], discovery name, or alias)")
		flagJSON       = global.Bool("json", false, "json output")
		flagTimeout    = global.Duration("timeout", defaultHTTPTimeout, "http timeout")
		flagDryRun     = global.Bool("dry-run", false, "log requests; block mutating requests")
		flagTraceHTTP  = global.Bool("trace-http", false, "log HTTP requests to stderr")
		flagHelp       = global.Bool("help", false, "print help")
		flagH          = global.Bool("h", false, "print help")
		flagVersion    = global.Bool("version", false, "print version")
		flagV          = global.Bool("v", false, "print version")
		flagDiscover   = global.Bool("discover", true, "allow discovery when needed")
		flagDiscTO     = global.Duration("discover-timeout", defaultDiscoveryTimeout, "discovery timeout")
		flagConfigPath = global.String("config", "", "config path (optional)")
	)

	if !parseOptions(global, args) {
		return 2
	}

	if *flagHelp || *flagH {
		usage(stdout)
		return 0
	}

	if *flagVersion || *flagV {
		fmt.Fprintln(stdout, Version)
		return 0
	}

	cmdArgs := global.Args()
	if len(cmdArgs) == 0 {
		usage(stderr)
		return 2
	}

	if cmdArgs[0] == "help" {
		if len(cmdArgs) < 2 || !usageCommand(stdout, cmdArgs[1]) {
			usage(stdout)
		}
		return 0
	}
	for i, arg := range cmdArgs[1:] {
		// Only commands with a flag set consume the end-of-options marker.
		if arg == "--" {
			cmd := cmdArgs[0]
			if cmd == "play" || cmd == "browse" || cmd == "playlists" ||
				(i > 0 && (cmd == "tunein" && cmdArgs[1] == "play" || cmd == "spotify" && (cmdArgs[1] == "play" || cmdArgs[1] == "login"))) {
				break
			}
			fmt.Fprintf(stderr, "%s: unexpected -- separator\n", cmd)
			return 2
		}
		if arg == "--help" || arg == "-h" || (i == 0 && arg == "help") {
			if !usageCommand(stdout, cmdArgs[0]) {
				usage(stdout)
			}
			return 0
		}
		key, _, _ := strings.Cut(arg, "=")
		switch key {
		case "--device", "-device", "--config", "-config", "--dry-run", "-dry-run":
			fmt.Fprintf(stderr, "%s must precede the command\n", key)
			return 2
		}
	}

	paths, err := config.Paths()
	if err != nil {
		fmt.Fprintf(stderr, "config paths: %v\n", err)
		return 1
	}
	if *flagConfigPath != "" {
		paths.ConfigPath = *flagConfigPath
	}

	cfg, err := config.Load(config.LoadOptions{Path: paths.ConfigPath})
	if err != nil {
		fmt.Fprintf(stderr, "config: %v\n", err)
		return 1
	}

	cache, err := config.LoadDiscoveryCache(paths.CachePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		fmt.Fprintf(stderr, "cache: %v\n", err)
		return 1
	}

	out := output.New(output.Options{
		JSON:   *flagJSON,
		Stdout: stdout,
		Stderr: stderr,
	})

	target := playerTarget{
		cfg: cfg, cache: cache, name: *flagDevice,
		discover: *flagDiscover, discoverTimeout: *flagDiscTO,
		options: bluos.Options{Timeout: *flagTimeout, DryRun: *flagDryRun},
	}
	if *flagTraceHTTP || *flagDryRun {
		target.options.Trace = stderr
	}
	switch cmdArgs[0] {
	case "version":
		fmt.Fprintln(stdout, Version)
		return 0
	case "completions":
		return cmdCompletions(out, cmdArgs[1:])
	case "devices":
		return cmdDevices(ctx, out, paths, cache, *flagDiscTO)
	case "status", "now":
		client := target.client(ctx, out)
		if client == nil {
			return 1
		}
		status, err := client.Status(ctx, bluos.StatusOptions{})
		if err != nil {
			out.Errorf("%s: %v", cmdArgs[0], err)
			return 1
		}
		out.Print(status)
		return 0
	case "watch":
		return cmdWatch(ctx, out, target, cmdArgs[1:])
	case "play", "pause", "stop", "next", "prev":
		return cmdPlayback(ctx, out, target, cmdArgs[0], cmdArgs[1:])
	case "shuffle":
		return cmdShuffle(ctx, out, target, cmdArgs[1:])
	case "repeat":
		return cmdRepeat(ctx, out, target, cmdArgs[1:])
	case "volume":
		return cmdVolume(ctx, out, target, cmdArgs[1:])
	case "mute":
		return cmdMute(ctx, out, target, cmdArgs[1:])
	case "group":
		return cmdGroup(ctx, out, target, cmdArgs[1:])
	case "queue":
		return cmdQueue(ctx, out, target, cmdArgs[1:])
	case "presets":
		return cmdPresets(ctx, out, target, cmdArgs[1:])
	case "browse":
		return cmdBrowse(ctx, out, target, cmdArgs[1:])
	case "playlists":
		return cmdPlaylists(ctx, out, target, cmdArgs[1:])
	case "inputs":
		return cmdInputs(ctx, out, target, cmdArgs[1:])
	case "tunein":
		return cmdTuneIn(ctx, out, target, cmdArgs[1:])
	case "spotify":
		return cmdSpotify(ctx, out, paths, target, cmdArgs[1:])
	case "sleep":
		return cmdSleep(ctx, out, target)
	case "diag":
		return cmdDiag(ctx, out, target)
	case "doctor":
		return cmdDoctor(ctx, out, *flagDiscTO, *flagTimeout)
	case "raw":
		return cmdRaw(ctx, out, target, cmdArgs[1:])
	default:
		out.Errorf("unknown command: %q", cmdArgs[0])
		usage(stderr)
		return 2
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "blu — BluOS CLI")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  blu [--help] [--version] [--device <id|name|alias>] [--json] <command> [args]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  version")
	fmt.Fprintln(w, "  completions bash|zsh")
	fmt.Fprintln(w, "  devices")
	fmt.Fprintln(w, "  status|now")
	fmt.Fprintln(w, "  watch status|sync")
	fmt.Fprintln(w, "  play [--url <url>] [--seek <seconds>] [--id <n>]")
	fmt.Fprintln(w, "  pause|stop|next|prev")
	fmt.Fprintln(w, "  shuffle on|off")
	fmt.Fprintln(w, "  repeat off|track|queue")
	fmt.Fprintln(w, "  volume get|set <0-100>|up|down")
	fmt.Fprintln(w, "  mute on|off|toggle")
	fmt.Fprintln(w, "  group status|add <slave> [--name <group>]|remove <slave>")
	fmt.Fprintln(w, "  queue list|clear|delete <id>|move <old> <new>|save <name>")
	fmt.Fprintln(w, "  presets list|load <id|+1|-1>")
	fmt.Fprintln(w, "  browse --key <key> [--q <query>] [--context]")
	fmt.Fprintln(w, "  playlists [--service <name>] [--category <cat>] [--expr <search>]")
	fmt.Fprintln(w, "  inputs [play <id>]")
	fmt.Fprintln(w, "  tunein search|play [--pick <n>] [--id <id>] <query>")
	fmt.Fprintln(w, "  spotify login|logout|open|devices|search|play")
	fmt.Fprintln(w, "  sleep")
	fmt.Fprintln(w, "  diag|doctor")
	fmt.Fprintln(w, "  raw <path> [--param k=v ...] [--write]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Env:")
	fmt.Fprintln(w, "  BLU_DEVICE  default device id/name/alias")
}

func usageCommand(w io.Writer, cmd string) bool {
	switch cmd {
	case "devices":
		fmt.Fprintln(w, "Usage:")
		fmt.Fprintln(w, "  blu devices")
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Notes:")
		fmt.Fprintln(w, "  - Runs discovery and refreshes the discovery cache.")
		return true
	case "spotify":
		fmt.Fprintln(w, "Usage:")
		fmt.Fprintln(w, "  blu spotify login [--client-id <id>] [--redirect <url>] [--no-open]")
		fmt.Fprintln(w, "  blu spotify logout")
		fmt.Fprintln(w, "  blu spotify open")
		fmt.Fprintln(w, "  blu spotify devices")
		fmt.Fprintln(w, "  blu spotify search <query>")
		fmt.Fprintln(w, "  blu spotify play [--type auto|artist|track] [--pick <n>] [--market US] [--wait <dur>] [--spotify-device <id>] [--no-activate] <query>")
		return true
	default:
		return false
	}
}
