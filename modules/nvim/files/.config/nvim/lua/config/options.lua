if vim.env.SSH_TTY or vim.env.SSH_CONNECTION then
  vim.g.clipboard = "osc52"
  vim.opt.clipboard = "unnamedplus"
end

-- ui2 is experimental and lives at vim._core.ui2 since Neovim 0.13.
local has_ui2, ui2 = pcall(require, "vim._core.ui2")
if has_ui2 and not vim.g.started_by_firenvim then
  ui2.enable({})
end

vim.opt.cmdheight = 0
vim.opt.winborder = "rounded"
vim.opt.showcmd = true
vim.opt.showtabline = 0
vim.opt.ignorecase = true
vim.opt.smarttab = true
vim.opt.tabstop = 2
vim.opt.wildignore:append({ "/node_modules/*" })
vim.opt.cursorline = true
vim.opt.cursorlineopt = "both"
vim.opt.signcolumn = "yes"
vim.opt.foldcolumn = "1"
vim.opt.foldlevel = 99
vim.opt.foldlevelstart = 99
vim.opt.foldenable = true

-- Disable session autoload on startup
vim.g.persistence_autoload = false
vim.g.autoformat = true
vim.g.lazyvim_ts_lsp = "tsc"
-- disable animations
vim.g.snacks_animate = false
--vim.opt.statuscolumn = "%s%=%l  "
-- Don't conceal
vim.opt.conceallevel = 0
