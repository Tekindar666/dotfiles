# Neovim Config

Built on [LazyVim](https://lazyvim.github.io).

## Structure

```
lua/
├── config/
│   ├── keymaps.lua     -- custom keybindings
│   ├── options.lua     -- vim options / globals
│   ├── lazy.lua        -- lazy.nvim bootstrap and LazyVim extras
│   ├── find_keys.lua   -- moves LazyVim's <leader>s keys to <leader>f
│   └── autocmds.lua    -- autocommands
└── plugins/
    ├── stable.lua      -- plugins in permanent use, plus the on/off list of LazyVim's own plugins
    └── experiment.lua  -- plugins still being tried out; move one to stable.lua once it stays
```

## Plugins

All plugins below are in `stable.lua` unless listed under Experiment.

### UI
- **nordic.nvim** — Nord-based colorscheme with Nordic Blur cursor, active-line, and diagnostic gutter colors
- **lualine.nvim** — minimal statusline matching tmux Nord palette
- **mini.icons** — icon provider

### Editor
- **oil.nvim** — file browser (`-` to open), hidden files shown
- **flash.nvim** — jump/treesitter motion (`s` / `S` / `r` / `R`)
- **pane navigation** (`config/keymaps.lua`) — `<C-h/j/k/l>` across nvim splits, then tmux or Rex panes
- **trouble.nvim** — diagnostics (`<leader>x*`), wrapped plain-text quickfix reading sets (`<leader>xq`), and file outline (`<leader>cs`)
- **render-markdown.nvim** — explicitly disabled; Markdown syntax highlighting and language support remain enabled
- **snacks.nvim** — floating picker with preview hidden; relative import-path copying (`<leader>fi`)
- **find keys** (`config/find_keys.lua`) — LazyVim's `<leader>s` search keys (picker, LSP symbols) live under `<leader>f`, e.g. `<leader>fg` grep; Icons is `<leader>fI`. Of LazyVim's own `<leader>f` keys only `<leader>ff` is kept.
- **messages and hover** — noice is disabled; Neovim's experimental ui2 (`config/options.lua`) draws the cmdline and messages, and `cmdheight = 0` hides the command line until it's used. Floats default to `winborder = "rounded"`. LSP hover (`K`) is capped at 80×20 with a single-line `DiagnosticInfo` border, and `config/autocmds.lua` gives it the editor background. blink.cmp's menu and docs use the same look without scrollbars.
- **conform.nvim** — formatter (`<leader>cf` and automatic formatting); Oxfmt for JS/TS, including JSX/TSX. Uses project-local Oxfmt when available, with Mason as a fallback.
- **nvim-lint** — Oxlint diagnostics for JS/TS on save. ESLint integration has been removed; existing projects must adopt Oxlint explicitly if they need equivalent lint rules.
- **TypeScript presets** — copy the configs from [`templates/typescript`](../../templates/typescript/README.md) into new projects. They are not applied globally.

### Git
- **gitsigns.nvim** — sign column + inline current-line blame
- LazyVim’s Lazygit shortcuts are removed.

### LSP / Completion
- **blink.cmp** — completion with automatic type/documentation details (super-tab preset, no ghost text)
- **nvim-lspconfig** — LSP config; inlay hints off, virtual text off, underline diagnostics
- **Mason** extras include `shellcheck`, `shfmt`, `jdtls`, `checkstyle`, `oxlint`, and `oxfmt`. After saving and restarting Neovim, use `:MasonInstall oxlint oxfmt` if they aren't installed yet. Previously installed ESLint/Prettier binaries are not automatically uninstalled.
- **tsc** — TypeScript 7's native TypeScript/JS language server (`tsc --lsp`)

### Experiment (`experiment.lua`)
- **nvim-surround** — surround text objects (`gsa`, `gsd`, `gsr`)
- **nvim-ufo** — LSP-backed code folding (`zR` / `zM`)
- **sidekick.nvim** — AI CLI integration in a Neovim terminal split; `<leader>aa` toggles pi, `<leader>ap` selects a saved prompt (`check`, `diagnostics`, `explain`, `implement`, `review`, `why`; built-in prompts are replaced), and `<leader>ai` enters a custom prompt. Next Edit Suggestions and Ctrl+. mappings are disabled.
- **md-preview.nvim** — Markdown preview in a terminal with glow (`<leader>cp`); LazyVim's markdown-preview.nvim is turned off
- **leetcode.nvim** — `:Leet`, TypeScript by default, with the snacks picker. The question panel starts hidden (`:Leet desc` shows it). The console is a full-width float pinned to the bottom; it's built from popups, so it can't be a real split.
