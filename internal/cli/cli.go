package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

type cliError struct {
	code int
	err  error
}

func (e *cliError) Error() string { return e.err.Error() }
func (e *cliError) Unwrap() error { return e.err }

func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	if errors.Is(err, context.Canceled) {
		return 1
	}
	if codeErr, ok := errors.AsType[*cliError](err); ok {
		return codeErr.code
	}
	return 1
}

type runtime struct {
	ctx         context.Context
	stdout      io.Writer
	json        bool
	dbPath      string
	archivePath string
}

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	jsonOut, args, err := pullJSONFlag(args)
	if err != nil {
		return usageErr(err)
	}
	global := newFlagSet("imsgcrawl")
	dbPath := scopeFlag(global, "db")
	archivePath := scopeFlag(global, "archive")
	versionFlag := global.Bool("version", false, "")
	if err := global.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(stdout)
			return nil
		}
		return usageErr(err)
	}
	rest := global.Args()
	if len(rest) > 1 && (rest[0] == "help" || rest[0] == "version") && hasHelpFlag(rest[1:]) {
		return printCommandUsage(stdout, rest[:1])
	}
	if *versionFlag || (len(rest) > 0 && rest[0] == "version") {
		_, _ = io.WriteString(stdout, version+"\n")
		return nil
	}
	if len(rest) == 0 && (*dbPath != "" || *archivePath != "") {
		return usageErr(errors.New("expected a command after --db PATH or --archive PATH"))
	}
	if len(rest) == 0 || rest[0] == "help" || rest[0] == "--help" || rest[0] == "-h" {
		if len(rest) > 1 && rest[0] == "help" {
			return printCommandUsage(stdout, rest[1:])
		}
		printUsage(stdout)
		return nil
	}
	r := &runtime{ctx: ctx, stdout: stdout, json: jsonOut, dbPath: *dbPath, archivePath: *archivePath}
	return r.dispatch(rest)
}

func scopeFlag(fs *flag.FlagSet, name string) *string {
	var value string
	fs.Func(name, "", func(arg string) error {
		if strings.TrimSpace(arg) == "" || (name == "chat" && strings.HasPrefix(arg, "-")) {
			return fmt.Errorf("--%s requires a non-empty value", name)
		}
		value = arg
		return nil
	})
	return &value
}

func pullJSONFlag(args []string) (bool, []string, error) {
	out := make([]string, 0, len(args))
	jsonOut := false
	for i, arg := range args {
		if arg == "--" {
			out = append(out, args[i:]...)
			break
		}
		switch arg {
		case "--db", "-db", "--archive", "-archive":
			if i+1 < len(args) && strings.HasPrefix(args[i+1], "-") {
				return false, nil, fmt.Errorf("%s requires a path (use %s=PATH for a leading dash)", arg, arg)
			}
		case "--chat", "-chat", "--limit", "-limit":
			if i+1 < len(args) && args[i+1] == "--json" {
				return false, nil, fmt.Errorf("%s requires a value", arg)
			}
		case "--json":
			jsonOut = true
			continue
		}
		out = append(out, arg)
	}
	return jsonOut, out, nil
}

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func hasHelpFlag(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if arg == "-h" || arg == "--help" || arg == "-help" {
			return true
		}
	}
	return false
}

func (r *runtime) dispatch(args []string) error {
	var run func([]string) error
	switch args[0] {
	case "metadata":
		run = r.runMetadata
	case "sync":
		run = r.runSync
	case "status":
		run = r.runStatus
	case "chats":
		run = r.runChats
	case "messages":
		run = r.runMessages
	case "search":
		run = r.runSearch
	case "contacts":
		run = r.runContacts
	default:
		return usageErr(fmt.Errorf("unknown command %q", args[0]))
	}
	if hasHelpFlag(args[1:]) {
		return printCommandUsage(r.stdout, args[:1])
	}
	return run(args[1:])
}

func (r *runtime) runMetadata(args []string) error {
	if len(args) != 0 {
		return usageErr(errors.New("metadata takes no arguments"))
	}
	return r.print(controlManifest())
}

func usageErr(err error) error {
	return &cliError{code: 2, err: err}
}
