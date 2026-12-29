-- Plugins I'm still trying out. Move one to stable.lua once it stays.
return {
  -- Surround text objects
  {
    "kylechui/nvim-surround",
    version = "^3.0.0",
    keys = {
      { "gsa", mode = { "n", "x" }, desc = "Add Surround" },
      { "gsd", mode = "n", desc = "Delete Surround" },
      { "gsr", mode = "n", desc = "Replace Surround" },
    },
    opts = {
      keymaps = {
        normal = "gsa",
        normal_cur = false,
        normal_line = false,
        normal_cur_line = false,
        visual = "gsa",
        visual_line = false,
        delete = "gsd",
        change = "gsr",
        change_line = false,
      },
    },
  },

  -- Code folding
  {
    "kevinhwang91/nvim-ufo",
    dependencies = { "kevinhwang91/promise-async" },
    event = { "BufReadPost", "BufNewFile" },
    opts = {},
    keys = {
      {
        "zR",
        function()
          require("ufo").openAllFolds()
        end,
        desc = "Open All Folds",
      },
      {
        "zM",
        function()
          require("ufo").closeAllFolds()
        end,
        desc = "Close All Folds",
      },
    },
  },

  {
    "folke/sidekick.nvim",
    opts = {
      nes = { enabled = false },
      cli = {
        win = {
          split = { width = 0.35 },
          keys = {
            hide_ctrl_dot = false,
          },
        },
      },
    },
    config = function(_, opts)
      require("sidekick").setup(opts)
      -- setup() deep-merges prompts with the built-in ones, so replace them afterwards
      require("sidekick.config").cli.prompts = {
        check = "Check my code in {file}. Is it correct? Point out problems, don't fix them.",
        diagnostics = "Explain these diagnostics in {file}. Should I fix them?\n{diagnostics}",
        explain = "What does {line} mean? Explain the syntax in simple words.",
        implement = "How do I implement {function}?",
        review = "Review my changes.",
        why = "Why is {this} written this way?",
      }
    end,
    keys = {
      {
        "<leader>aa",
        function()
          require("sidekick.cli").toggle({ name = "pi", focus = true })
        end,
        desc = "Sidekick Toggle Pi",
      },
      {
        "<leader>as",
        function()
          require("sidekick.cli").select()
        end,
        desc = "Select CLI",
      },
      {
        "<leader>ad",
        function()
          require("sidekick.cli").close()
        end,
        desc = "Detach a CLI Session",
      },
      {
        "<leader>at",
        function()
          require("sidekick.cli").send({ msg = "{this}" })
        end,
        mode = { "x", "n" },
        desc = "Send This",
      },
      {
        "<leader>af",
        function()
          require("sidekick.cli").send({ msg = "{file}" })
        end,
        desc = "Send File",
      },
      {
        "<leader>av",
        function()
          require("sidekick.cli").send({ msg = "{selection}" })
        end,
        mode = { "x" },
        desc = "Send Visual Selection",
      },
      {
        "<leader>ap",
        function()
          require("sidekick.cli").prompt()
        end,
        mode = { "n", "x" },
        desc = "Sidekick Select Prompt",
      },
      {
        "<leader>ai",
        function()
          vim.ui.input({ prompt = "Ask AI: " }, function(input)
            if input and input:match("%S") then
              require("sidekick.cli").send({ msg = input })
            end
          end)
        end,
        desc = "Sidekick Custom Prompt",
      },
    },
  },

  {
    "topazape/md-preview.nvim",
    ft = { "markdown" },
    cmd = { "MPToggle", "MPOpen", "MPClose", "MPRefresh" },
    keys = {
      { "<leader>cp", "<cmd>MPToggle<cr>", ft = "markdown", desc = "Markdown Preview" },
    },
    main = "md-preview",
    opts = {
      viewer = {
        exec = "glow",
        args = { "-s", "dark" },
      },
    },
  },

  {
    "kawre/leetcode.nvim",
    cmd = "Leet",
    build = ":TSUpdate html",
    dependencies = {
      "nvim-lua/plenary.nvim",
      "MunifTanjim/nui.nvim",
    },
    opts = {
      lang = "typescript",
      cn = { enabled = false },
      picker = { provider = "snacks-picker" },
      console = {
        size = { width = "100%", height = "40%" },
      },
      hooks = {
        question_enter = {
          function(question)
            question.description:hide()
            -- The console is built from floating popups, so it can't be a real split; pin it to the bottom edge instead.
            question.console:update({ position = { row = "100%", col = 0 } })
            -- Keep the console open when focus leaves it; it normally hides on BufLeave/WinLeave.
            for _, popup in ipairs(question.console.popups) do
              popup.handle_leave = function() end
            end
          end,
        },
      },
      plugins = { non_standalone = true },
      injector = {
        typescript = {
          before = {
            "class ListNode {",
            "  val: number;",
            "  next: ListNode | null;",
            "",
            "  constructor(val = 0, next: ListNode | null = null) {",
            "    this.val = val;",
            "    this.next = next;",
            "  }",
            "}",
          },
        },
      },
      theme = {
        normal = { fg = "#d8dee9" },
        alt = { fg = "#9aa5b5" },
      },
    },
  },
}
