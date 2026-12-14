package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Tekindar666/dotfiles/tui/internal/module"
	"github.com/Tekindar666/dotfiles/tui/internal/plan"
	"github.com/Tekindar666/dotfiles/tui/internal/ui"
)

const usage = `Usage:
  dotfiles [--home DIR] [--repo DIR] [--skip-packages]          interactive TUI
  dotfiles plan  [--modules a,b|all] [--home DIR] [--repo DIR] [--skip-packages]
  dotfiles apply [--dry-run | --yes] [--modules a,b|all] [--home DIR] [--repo DIR] [--skip-packages]
  dotfiles --version                                          print the version and exit

Flags:
`

var version = "dev"

type options struct {
	command      string
	version      bool
	home         string
	repo         string
	modules      string
	modulesSet   bool
	skipPackages bool
	dryRun       bool
	yes          bool
}

func main() {
	err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func parse(args []string) (options, error) {
	var o options
	fs := flag.NewFlagSet("dotfiles", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), usage)
		fs.PrintDefaults()
	}
	fs.StringVar(&o.home, "home", os.Getenv("HOME"), "home directory to link into")
	fs.StringVar(&o.repo, "repo", "", "dotfiles repo (default: current dir if it has modules/)")
	fs.StringVar(&o.modules, "modules", "", "comma-separated modules to pick, or \"all\"")
	fs.BoolVar(&o.skipPackages, "skip-packages", false, "do not install packages")
	fs.BoolVar(&o.dryRun, "dry-run", false, "apply: print the plan and run steps with DRY_RUN=1")
	fs.BoolVar(&o.yes, "yes", false, "apply: do not ask for confirmation")
	fs.BoolVar(&o.version, "version", false, "print the version and exit")
	// Flags may come before and after the command, e.g. --repo X apply --yes.
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if rest := fs.Args(); len(rest) > 0 {
		o.command = rest[0]
		if err := fs.Parse(rest[1:]); err != nil {
			return o, err
		}
		if fs.NArg() > 0 {
			return o, fmt.Errorf("unexpected argument %q", fs.Arg(0))
		}
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "modules" {
			o.modulesSet = true
		}
	})
	switch o.command {
	case "", "plan", "apply":
	default:
		return o, fmt.Errorf("unknown command %q", o.command)
	}
	if (o.dryRun || o.yes) && o.command != "apply" {
		return o, errors.New("--dry-run and --yes only work with apply")
	}
	if o.dryRun && o.yes {
		return o, errors.New("--dry-run and --yes cannot be combined")
	}
	if o.modulesSet && o.command == "" {
		return o, errors.New("--modules only works with plan and apply")
	}
	return o, nil
}

func resolvePaths(o *options) error {
	if o.repo == "" {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		if fi, err := os.Stat(filepath.Join(wd, "modules")); err != nil || !fi.IsDir() {
			return errors.New("no modules/ in the current directory; pass --repo")
		}
		o.repo = wd
	}
	if o.home == "" {
		return errors.New("HOME is not set; pass --home")
	}
	var err error
	if o.repo, err = filepath.Abs(o.repo); err != nil {
		return err
	}
	o.home, err = filepath.Abs(o.home)
	return err
}

func picks(env *plan.Env, o options) ([]string, error) {
	if !o.modulesSet {
		return env.InitialPicks()
	}
	if o.modules == "all" {
		return module.AvailableNames(env.Modules, env.Platform), nil
	}
	var names []string
	for _, n := range strings.Split(o.modules, ",") {
		if n = strings.TrimSpace(n); n != "" {
			names = append(names, n)
		}
	}
	return names, nil
}

func run(args []string) error {
	o, err := parse(args)
	if err != nil {
		return err
	}
	if o.version {
		fmt.Println(version)
		return nil
	}
	if err := resolvePaths(&o); err != nil {
		return err
	}
	platform, err := plan.DetectPlatform()
	if err != nil {
		return err
	}
	env, err := plan.Load(o.repo, o.home, platform, o.skipPackages)
	if err != nil {
		return err
	}
	picked, err := picks(env, o)
	if err != nil {
		return err
	}

	if o.command == "" {
		p, ok, err := ui.Run(env, picked)
		if err != nil || !ok {
			return err
		}
		return env.Apply(p, os.Stdout)
	}

	p, err := env.Build(picked)
	if err != nil {
		return err
	}
	for _, line := range p.Lines() {
		fmt.Println(line)
	}
	switch {
	case o.command == "plan":
		return nil
	case o.dryRun:
		return env.DryRun(p, os.Stdout)
	case !o.yes && !confirm():
		return errors.New("aborted")
	}
	return env.Apply(p, os.Stdout)
}

func confirm() bool {
	fmt.Print("Apply this plan? [y/N] ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}
