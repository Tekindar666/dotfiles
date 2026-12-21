-- Every plugin that `lazyvim.plugins` (LazyVim core) installs. Set `enabled = false` to drop one.
return {
  -- init
  { "folke/lazy.nvim", enabled = true },
  { "LazyVim/LazyVim", enabled = true },
  { "folke/snacks.nvim", enabled = true },

  -- coding
  { "folke/lazydev.nvim", enabled = true },
  -- not sure if i used it
  { "folke/ts-comments.nvim", enabled = true },
  { "nvim-mini/mini.ai", enabled = false },
  { "nvim-mini/mini.pairs", enabled = true },

  -- colorscheme
  { "folke/tokyonight.nvim", enabled = false },
  { "catppuccin/nvim", name = "catppuccin", enabled = false },

  -- editor
  { "folke/flash.nvim", enabled = true },
  { "folke/todo-comments.nvim", enabled = false },
  { "folke/trouble.nvim", enabled = true },
  { "folke/which-key.nvim", enabled = true },
  { "lewis6991/gitsigns.nvim", enabled = true },
  { "MagicDuck/grug-far.nvim", enabled = false },

  -- formatting and linting
  { "stevearc/conform.nvim", enabled = true },
  { "mfussenegger/nvim-lint", enabled = true },

  -- lsp
  { "neovim/nvim-lspconfig", enabled = true },
  { "mason-org/mason.nvim", enabled = true },
  { "mason-org/mason-lspconfig.nvim", enabled = true },

  -- treesitter
  { "nvim-treesitter/nvim-treesitter", enabled = true },
  { "nvim-treesitter/nvim-treesitter-textobjects", enabled = true },
  { "windwp/nvim-ts-autotag", enabled = true },

  -- ui
  { "akinsho/bufferline.nvim", enabled = false },
  { "folke/noice.nvim", enabled = true },
  -- not sure if i used it
  { "MunifTanjim/nui.nvim", enabled = true },
  { "nvim-lualine/lualine.nvim", enabled = true },
  { "nvim-mini/mini.icons", enabled = true },

  -- util
  -- not sure if i used it
  { "folke/persistence.nvim", enabled = true },
  -- not sure if i used it
  { "nvim-lua/plenary.nvim", enabled = true },
}
