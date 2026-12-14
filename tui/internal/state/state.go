package state

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type file struct {
	Modules []string `toml:"modules"`
}

func Path(home string) string {
	return filepath.Join(home, ".config", "dotfiles", "state.toml")
}

// Load returns the saved picked modules; found is false on first run.
func Load(home string) (modules []string, found bool, err error) {
	var f file
	_, err = toml.DecodeFile(Path(home), &f)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return f.Modules, true, nil
}

func Save(home string, modules []string) error {
	path := Path(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(file{Modules: append([]string{}, modules...)}); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
