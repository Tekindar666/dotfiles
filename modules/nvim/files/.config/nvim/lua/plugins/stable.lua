-- Plugins I use for good. Plugins I'm still trying out live in experiment.lua.
-- Keep quickfix notes in supplied reading order, including repeated visits to a file.
local quickfix = {
  groups = {},
  sort = {},
  format = "{severity_icon} {filename} {pos} {text:Normal}",
  win = { wo = { wrap = true, linebreak = true } },
}

return {
  -- Every plugin that `lazyvim.plugins` (LazyVim core) installs. Set `enabled = false` to drop one.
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
  { "folke/noice.nvim", enabled = false },
  -- not sure if i used it
  { "MunifTanjim/nui.nvim", enabled = true },
  { "nvim-lualine/lualine.nvim", enabled = true },
  { "nvim-mini/mini.icons", enabled = true },

  -- util
  -- not sure if i used it
  { "folke/persistence.nvim", enabled = true },
  -- not sure if i used it
  { "nvim-lua/plenary.nvim", enabled = true },

  {
    "AlexvZyl/nordic.nvim",
    lazy = false,
    priority = 1000,
    config = function()
      require("nordic").setup({
        transparent = {
          bg = true,
          float = false,
        },
      })
      require("nordic").load()
      vim.api.nvim_create_autocmd("ColorScheme", {
        callback = function()
          vim.api.nvim_set_hl(0, "Cursor", { fg = "#242933", bg = "#BBC3D4" })
          vim.api.nvim_set_hl(0, "TermCursor", { link = "Cursor" })
          vim.api.nvim_set_hl(0, "CursorLine", { bg = "#1A1E25" })
          vim.api.nvim_set_hl(0, "CursorLineNr", { fg = "#FFFFFF", bold = true })
          vim.api.nvim_set_hl(0, "LineNr", { fg = "#3B4252" })
          vim.api.nvim_set_hl(0, "LineNrAbove", { fg = "#3B4252" })
          vim.api.nvim_set_hl(0, "LineNrBelow", { fg = "#3B4252" })
          vim.api.nvim_set_hl(0, "DiagnosticLineNrError", { fg = "#C5727A", bold = true })
          vim.api.nvim_set_hl(0, "DiagnosticLineNrWarn", { fg = "#EBCB8B", bold = true })
          vim.api.nvim_set_hl(0, "DiagnosticLineNrInfo", { fg = "#88C0D0", bold = true })
          vim.api.nvim_set_hl(0, "DiagnosticLineNrHint", { fg = "#B1C89D", bold = true })
          vim.api.nvim_set_hl(0, "TabLineFill", { bg = "#242933", underline = true, sp = "#4c566a" })
          vim.api.nvim_set_hl(0, "Visual", { bg = "#3F5071" })
          vim.api.nvim_set_hl(0, "SnacksPickerFile", { fg = "#d8dee9" })
          vim.api.nvim_set_hl(0, "SnacksPickerDir", { fg = "#d8dee9" })
          vim.api.nvim_set_hl(0, "SnacksPickerMatch", { fg = "#88c0d0", bold = true })
          vim.api.nvim_set_hl(0, "DiagnosticSignError", { fg = "#C5727A" })
          vim.api.nvim_set_hl(0, "DiagnosticSignWarn", { fg = "#EBCB8B" })
          vim.api.nvim_set_hl(0, "DiagnosticSignInfo", { fg = "#88C0D0" })
          vim.api.nvim_set_hl(0, "DiagnosticSignHint", { fg = "#B1C89D" })
          vim.api.nvim_set_hl(0, "@markup.strong", { fg = "#a3be8c", bold = true })
        end,
      })
      vim.cmd.colorscheme("nordic")
    end,
  },

  -- Lualine statusline (styled to match tmux: transparent, Nord palette, minimal)
  {
    "nvim-lualine/lualine.nvim",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    config = function()
      local colors = {
        dim = "#4c566a",
        fg = "#d8dee9",
        bg = "NONE",
      }

      local text = { fg = colors.fg, bg = colors.bg, gui = "italic" }

      local tmux_theme = {
        normal = { a = text, b = text, c = text, x = text, y = text, z = text },
        insert = { a = text },
        visual = { a = text },
        replace = { a = text },
        command = { a = text },
        terminal = { a = text },
        inactive = {
          a = { fg = colors.dim, bg = colors.bg },
          b = { fg = colors.dim, bg = colors.bg },
          c = { fg = colors.dim, bg = colors.bg },
        },
      }

      local function relative_path()
        local path
        local directory
        if vim.bo.filetype == "oil" then
          path = require("oil").get_current_dir()
          directory = path
        elseif vim.bo.buftype == "" then
          local filename = vim.api.nvim_buf_get_name(0)
          if filename ~= "" then
            path = filename
            directory = vim.fs.dirname(filename)
          end
        end
        if not path then
          return ""
        end

        local root = vim.fs.root(directory, ".git") or vim.fn.getcwd()
        local relative = vim.fs.relpath(root, path)
        return relative == "" and "." or relative or path
      end

      vim.api.nvim_set_hl(0, "StatusLine", { bg = "NONE" })
      vim.api.nvim_set_hl(0, "StatusLineNC", { bg = "NONE" })

      require("lualine").setup({
        options = {
          theme = tmux_theme,
          component_separators = "",
          section_separators = "",
          globalstatus = true,
        },
        sections = {
          lualine_a = {
            {
              "mode",
              fmt = function(name)
                return "-- " .. name .. " --"
              end,
            },
          },
          lualine_b = { relative_path },
          lualine_c = { "branch" },
          lualine_x = {
            {
              "diagnostics",
              diagnostics_color = { error = text, warn = text, info = text, hint = text },
            },
          },
          lualine_y = {
            {
              "diff",
              diff_color = { added = text, modified = text, removed = text },
            },
          },
          lualine_z = { "lsp_status" },
        },
        inactive_sections = {
          lualine_a = {},
          lualine_b = {},
          lualine_c = {},
          lualine_x = {},
          lualine_y = {},
          lualine_z = {},
        },
        extensions = { "aerial" },
      })
    end,
  },

  -- The Markdown extra provides this plugin; conceallevel alone does not disable it.
  { "MeanderingProgrammer/render-markdown.nvim", enabled = false },

  -- Snacks picker layout
  {
    "folke/snacks.nvim",
    keys = function(_, keys)
      local find_keys = require("config.find_keys")
      keys = vim.tbl_filter(function(key)
        local lhs = type(key) == "table" and key[1]
        return not find_keys.is_find(lhs) or lhs == "<leader>ff"
      end, keys)
      return vim.list_extend(find_keys.move(keys), {
        { "<leader>,", false },
        { "<leader>fB", false },
        { "<leader><space>", false },
        { "<leader>/", false },
        {
          "<leader>e",
          function()
            Snacks.explorer({ cwd = LazyVim.root() })
          end,
          desc = "Explorer Snacks (root dir)",
        },
        {
          "<leader>E",
          function()
            Snacks.explorer()
          end,
          desc = "Explorer Snacks (cwd)",
        },
      })
    end,
    opts = {
      dashboard = {
        preset = {
          keys = {
            { icon = "󰙅 ", key = "e", desc = "Explore", action = ":Oil" },
            { icon = " ", key = "f", desc = "Find File", action = ":lua Snacks.dashboard.pick('files')" },
            { icon = " ", key = "g", desc = "Find Text", action = ":lua Snacks.dashboard.pick('live_grep')" },
            { icon = "󰒲 ", key = "L", desc = "Lazy", action = ":Lazy" },
            { icon = " ", key = "q", desc = "Quit", action = ":qa" },
            { icon = " ", key = "l", desc = "LeetCode", action = ":Leet" },
          },
        },
      },
      picker = {
        layout = { preset = "default" },
        win = {
          preview = {
            wo = { wrap = true },
          },
        },
        ignored = true,
      },
      zen = {
        win = {
          backdrop = {
            transparent = false,
            blend = 90,
          },
        },
      },
    },
  },

  {
    "folke/flash.nvim",
    event = "VeryLazy",
    ---@type Flash.Config
    opts = {},
    keys = {
      {
        "s",
        mode = { "n", "x", "o" },
        function()
          require("flash").jump()
        end,
        desc = "Flash",
      },
      {
        "S",
        mode = { "n", "x", "o" },
        function()
          require("flash").treesitter()
        end,
        desc = "Flash Treesitter",
      },
      {
        "r",
        mode = "o",
        function()
          require("flash").remote()
        end,
        desc = "Remote Flash",
      },
      {
        "R",
        mode = { "o", "x" },
        function()
          require("flash").treesitter_search()
        end,
        desc = "Treesitter Search",
      },
      {
        "<c-s>",
        mode = { "c" },
        function()
          require("flash").toggle()
        end,
        desc = "Toggle Flash Search",
      },
    },
  },

  -- File exploerer
  {
    "stevearc/oil.nvim",
    ---@module 'oil'
    ---@type oil.SetupOpts
    opts = {
      keymaps = {
        ["<C-h>"] = false,
        ["<C-l>"] = false,
      },
      view_options = {
        show_hidden = true,
      },
    },
    -- Optional dependencies
    dependencies = { { "nvim-mini/mini.icons", opts = {} } },
    -- dependencies = { "nvim-tree/nvim-web-devicons" }, -- use if you prefer nvim-web-devicons
    -- Lazy loading is not recommended because it is very tricky to make it work correctly in all situations.
    lazy = false,
  },

  -- Trouble diagnostics
  {
    "folke/trouble.nvim",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    opts = {
      focus = true,
      modes = { quickfix = quickfix, qflist = quickfix },
    },
    cmd = "Trouble",
    keys = {
      { "<leader>xw", "<cmd>Trouble diagnostics toggle<CR>", desc = "Open trouble workspace diagnostics" },
      { "<leader>xd", "<cmd>Trouble diagnostics toggle filter.buf=0<CR>", desc = "Open trouble document diagnostics" },
      { "<leader>xq", "<cmd>Trouble quickfix toggle<CR>", desc = "Open trouble quickfix list" },
      { "<leader>xl", "<cmd>Trouble loclist toggle<CR>", desc = "Open trouble location list" },
      { "<leader>xx", false },
      { "<leader>xX", false },
      { "<leader>xQ", false },
      { "<leader>xL", false },
    },
  },

  -- auto format
  {
    "stevearc/conform.nvim",
    event = { "BufWritePre" },
    cmd = { "ConformInfo" },
    -- This will provide type hinting with LuaLS
    ---@module "conform"
    ---@type conform.setupOpts
    opts = {
      formatters_by_ft = {
        lua = { "stylua" },
        javascript = { "oxfmt" },
        javascriptreact = { "oxfmt" },
        typescript = { "oxfmt" },
        typescriptreact = { "oxfmt" },
      },
      default_format_opts = {
        lsp_format = "fallback",
      },
      formatters = {
        oxfmt = {
          command = require("conform.util").from_node_modules("oxfmt"),
          args = { "--stdin-filepath", "$FILENAME" },
          stdin = true,
          cwd = require("conform.util").root_file({
            ".oxfmtrc.json",
            ".oxfmtrc.jsonc",
            "oxfmt.config.ts",
            "oxfmt.config.mts",
            "package.json",
            ".git",
          }),
        },
        shfmt = {
          append_args = { "-i", "2" },
        },
      },
    },
  },

  -- better diagnostics
  {
    "rachartier/tiny-inline-diagnostic.nvim",
    event = "VeryLazy",
    priority = 1000,
    opts = {
      hi = {
        background = "Normal",
      },
      options = {
        show_source = {
          enabled = true,
        },
        multilines = {
          enabled = true,
        },
        show_all_diags_on_cursorline = true,
        show_diags_only_under_cursor = true,
      },
    },
  },

  { "iamcco/markdown-preview.nvim", enabled = false },

  {
    "ThePrimeagen/harpoon",
    branch = "harpoon2",
    dependencies = { "nvim-lua/plenary.nvim" },
    keys = function(_, keys)
      return vim.tbl_filter(function(key)
        return not key[1]:match("^<leader>%d$")
      end, keys)
    end,
  },

  -- Inline git blame
  {
    "lewis6991/gitsigns.nvim",
    opts = {
      current_line_blame = true,
      -- current_line_blame_formatter = "  <author>, <author_time:%Y-%m-%d>",
      current_line_blame_opts = { delay = 300 },
    },
  },

  {
    "saghen/blink.cmp",
    opts = {
      keymap = {
        preset = "super-tab",
        ["<Tab>"] = { "snippet_forward", "select_and_accept", "fallback" },
        ["<S-Tab>"] = { "snippet_backward", "fallback" },
      },
      completion = {
        trigger = {
          show_in_snippet = false,
        },
        list = {
          selection = {
            preselect = function()
              return not require("blink.cmp").snippet_active({ direction = 1 })
            end,
          },
        },
        menu = {
          auto_show_delay_ms = 200,
          border = "single",
          scrollbar = false,
          winhighlight = "Normal:Normal,FloatBorder:DiagnosticInfo,CursorLine:BlinkCmpMenuSelection,Search:None",
        },
        documentation = {
          auto_show = true,
          auto_show_delay_ms = 200,
          window = {
            border = "single",
            scrollbar = false,
            winhighlight = "Normal:Normal,FloatBorder:DiagnosticInfo,EndOfBuffer:Normal",
          },
        },
        ghost_text = {
          enabled = false,
        },
      },
      signature = {
        enabled = false,
      },
      cmdline = {
        completion = {
          menu = {
            draw = {
              columns = {
                { "label", "label_description", gap = 1 },
              },
            },
          },
          ghost_text = {
            enabled = false,
          },
        },
      },
    },
  },

  {
    "mason-org/mason.nvim",
    opts = function(_, opts)
      vim.list_extend(opts.ensure_installed, {
        "shellcheck",
        "shfmt",
        "jdtls",
        "checkstyle",
        "oxlint",
        "oxfmt",
      })
    end,
  },

  {
    "mfussenegger/nvim-lint",
    opts = {
      events = { "BufWritePost" },
      linters_by_ft = {
        javascript = { "oxlint" },
        javascriptreact = { "oxlint" },
        markdown = {},
        typescript = { "oxlint" },
        typescriptreact = { "oxlint" },
      },
    },
  },

  {
    "neovim/nvim-lspconfig",
    opts = {
      inlay_hints = {
        enabled = false,
      },
      diagnostics = {
        virtual_text = false,
        underline = true,
        severity_sort = true,
        signs = {
          text = {
            [vim.diagnostic.severity.ERROR] = "",
            [vim.diagnostic.severity.WARN] = "",
            [vim.diagnostic.severity.INFO] = "",
            [vim.diagnostic.severity.HINT] = "",
          },
          numhl = {
            [vim.diagnostic.severity.ERROR] = "DiagnosticLineNrError",
            [vim.diagnostic.severity.WARN] = "DiagnosticLineNrWarn",
            [vim.diagnostic.severity.INFO] = "DiagnosticLineNrInfo",
            [vim.diagnostic.severity.HINT] = "DiagnosticLineNrHint",
          },
        },
        float = { border = "rounded" },
      },
      servers = {
        eslint = { enabled = false },
        tsc = {
          settings = {
            ["js/ts"] = {
              inlayHints = {
                parameterNames = { enabled = "all" },
                parameterTypes = { enabled = true },
                variableTypes = { enabled = true },
                propertyDeclarationTypes = { enabled = true },
                functionLikeReturnTypes = { enabled = true },
                enumMemberValues = { enabled = true },
              },
            },
          },
        },
      },
    },
  },

  {
    "neovim/nvim-lspconfig",
    opts = function(_, opts)
      local server = opts.servers["*"]
      server.keys = require("config.find_keys").move(server.keys or {})
      local border = vim.tbl_map(function(char)
        return { char, "DiagnosticInfo" }
      end, { "┌", "─", "┐", "│", "┘", "─", "└", "│" })
      table.insert(server.keys, {
        "K",
        function()
          vim.lsp.buf.hover({ border = border, max_width = 80, max_height = 20 })
        end,
        desc = "Hover",
      })
    end,
  },
}
