return {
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
}
