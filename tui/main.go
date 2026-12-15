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
	"github.com/Tekindar666/dotfiles/tui/internal/skill"
	"github.com/Tekindar666/dotfiles/tui/internal/ui"
)

const usage = `Usage:
  dotfiles [--home DIR] [--repo DIR] [--skip-packages]          interactive TUI
  dotfiles plan  [--modules a,b|all] [--home DIR] [--repo DIR] [--skip-packages]
  dotfiles apply [--dry-run | --yes] [--modules a,b|all] [--home DIR] [--repo DIR] [--skip-packages]
  dotfiles skills [--repo DIR]                                list the Pi skills in this repo
  dotfiles skills rm NAME... [--yes] [--repo DIR]             remove skill folders (left uncommitted)
  dotfiles --version                                          print the version and exit

Flags:
`

var version = "dev"

type options struct {
	command      string
	args         []string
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
	fs.BoolVar(&o.yes, "yes", false, "apply, skills rm: do not ask for confirmation")
	fs.BoolVar(&o.version, "version", false, "print the version and exit")
	// Flags may come before and after the command, e.g. --repo X apply --yes.
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if rest := fs.Args(); len(rest) > 0 {
		o.command = rest[0]
		for rest = rest[1:]; ; rest = fs.Args()[1:] {
			if err := fs.Parse(rest); err != nil {
				return o, err
			}
			if fs.NArg() == 0 {
				break
			}
			o.args = append(o.args, fs.Arg(0))
		}
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "modules" {
			o.modulesSet = true
		}
	})
	switch o.command {
	case "", "plan", "apply":
		if len(o.args) > 0 {
			return o, fmt.Errorf("unexpected argument %q", o.args[0])
		}
	case "skills":
		return o, parseSkills(o)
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

func parseSkills(o options) error {
	switch {
	case o.modulesSet || o.dryRun:
		return errors.New("--modules and --dry-run do not work with skills")
	case len(o.args) == 0:
		if o.yes {
			return errors.New("--yes only works with skills rm")
		}
	case o.args[0] != "rm":
		return fmt.Errorf("unknown skills command %q", o.args[0])
	case len(o.args) == 1:
		return errors.New("skills rm needs at least one skill name")
	}
	return nil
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
	if o.command == "skills" {
		return runSkills(o)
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
	case !o.yes && !confirm("Apply this plan?"):
		return errors.New("aborted")
	}
	return env.Apply(p, os.Stdout)
}

func runSkills(o options) error {
	if len(o.args) == 0 {
		skills, err := skill.List(o.repo)
		if err != nil {
			return err
		}
		width := 0
		for _, s := range skills {
			width = max(width, len(s.Label()))
		}
		for _, s := range skills {
			fmt.Println(strings.TrimRight(fmt.Sprintf("%-*s  %s", width, s.Label(), s.Description), " "))
		}
		return nil
	}
	names := o.args[1:]
	skills, err := skill.Check(o.repo, names)
	if err != nil {
		return err
	}
	for _, s := range skills {
		fmt.Println("remove " + s.Path)
	}
	if !o.yes && !confirm("Remove these skills?") {
		return errors.New("aborted")
	}
	removed, err := skill.Remove(o.repo, names)
	for _, s := range removed {
		fmt.Println("==> removed " + s.Path)
	}
	if err != nil {
		return err
	}
	fmt.Println("==> left uncommitted; review and commit the removal with git")
	return nil
}

func confirm(prompt string) bool {
	fmt.Print(prompt + " [y/N] ")
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}
