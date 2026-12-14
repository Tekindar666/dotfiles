package step

import (
	"os"
	"os/exec"
	"strings"
)

type Step struct {
	Module    string
	ModuleDir string
	Path      string
}

type Env struct {
	Repo     string
	Home     string
	Platform string
	DryRun   bool
}

func (s Step) String() string { return "step " + s.Module + " " + s.Path }

func Run(s Step, env Env) error {
	dry := "0"
	if env.DryRun {
		dry = "1"
	}
	cmd := exec.Command("bash", s.Path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "HOME=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env,
		"HOME="+env.Home,
		"DOTFILES_DIR="+env.Repo,
		"MODULE_DIR="+s.ModuleDir,
		"PLATFORM="+env.Platform,
		"DRY_RUN="+dry,
	)
	return cmd.Run()
}
