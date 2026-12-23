-- Keymaps are automatically loaded on the VeryLazy event
-- Default keymaps that are always set: https://github.com/LazyVim/LazyVim/blob/main/lua/lazyvim/config/keymaps.lua
-- Add any additional keymaps here
vim.g.mapleader = " "

local keymap = vim.keymap -- for conciseness

-- clear search highlights
keymap.set("n", "<leader>nh", ":nohl<CR>", { desc = "Clear search highlights" })

-- exit terminal mode with Alt-n
keymap.set("t", "<A-n>", "<C-\\><C-n>", { desc = "Exit terminal mode" })

-- double escape to exit terminal mode
keymap.set("t", "<Esc><Esc>", "<C-\\><C-n>", { desc = "Exit terminal mode" })

-- open oil with -
keymap.set("n", "-", "<cmd>Oil<CR>", { desc = "Open Parent Directory (Oil)" })

for _, lhs in ipairs({
  "<leader>gg",
  "<leader>gG",
  "<S-h>",
  "<S-l>",
  "[b",
  "]b",
  "<leader>bb",
  "<leader>`",
  "<leader>bd",
  "<leader>bo",
  "<leader>bi",
  "<leader>bD",
  "<leader><tab>l",
  "<leader><tab>o",
  "<leader><tab>f",
  "<leader><tab><tab>",
  "<leader><tab>]",
  "<leader><tab>d",
  "<leader><tab>[",
  "<leader>uA",
  "<C-Up>",
  "<C-Down>",
  "<C-Left>",
  "<C-Right>",
  "<leader>wm",
  "<leader>ur",
}) do
  if vim.fn.maparg(lhs, "n") ~= "" then
    keymap.del("n", lhs)
  end
end

-- copy the current file's project-relative path
keymap.set("n", "<leader>yp", function()
  local file = vim.api.nvim_buf_get_name(0)
  if file == "" then
    vim.notify("Current buffer has no file", vim.log.levels.WARN)
    return
  end

  local path = vim.fs.relpath(LazyVim.root(), file) or file
  vim.fn.setreg("+", path)
  vim.notify("Copied " .. path)
end, { desc = "Yank File Path" })

-- copy a selected file's import path relative to the current file
keymap.set("n", "<leader>fi", function()
  local current_file = vim.api.nvim_buf_get_name(0)
  if current_file == "" then
    vim.notify("Current buffer has no file", vim.log.levels.WARN)
    return
  end

  local current_dir = vim.fs.dirname(current_file)
  local root = LazyVim.root()
  Snacks.picker.files({
    cwd = root,
    ignored = false,
    title = "Copy Relative Import Path",
    confirm = function(picker, item)
      picker:close()
      local target = Snacks.picker.util.path(item)
      local source_path = vim.fs.relpath(root, current_dir)
      local target_path = target and vim.fs.relpath(root, target)
      if not source_path or not target_path then
        vim.notify("Could not calculate relative import path", vim.log.levels.ERROR)
        return
      end

      local source_parts = source_path == "." and {} or vim.split(source_path, "/", { plain = true })
      local target_parts = vim.split(target_path, "/", { plain = true })
      local shared = 1
      while source_parts[shared] and source_parts[shared] == target_parts[shared] do
        shared = shared + 1
      end

      local relative_parts = {}
      for _ = shared, #source_parts do
        table.insert(relative_parts, "..")
      end
      for index = shared, #target_parts do
        table.insert(relative_parts, target_parts[index])
      end

      local relative = table.concat(relative_parts, "/"):gsub("%.ts$", "")
      if not vim.startswith(relative, "../") then
        relative = "./" .. relative
      end

      vim.fn.setreg("+", relative)
      vim.notify("Copied " .. relative)
    end,
  })
end, { desc = "Find Import Path" })

-- visual mode mappings
keymap.set("v", "<", "<gv", { desc = "Indent left and reselect" })
keymap.set("v", ">", ">gv", { desc = "Indent right and reselect" })
vim.keymap.set("v", "<leader>C", "gc", { desc = "Comment/uncomment selection", remap = true })

-- move between nvim splits, then out to the tmux or Rex pane beside nvim
for key, dir in pairs({
  h = { rex = "left", tmux = "L" },
  j = { rex = "down", tmux = "D" },
  k = { rex = "up", tmux = "U" },
  l = { rex = "right", tmux = "R" },
}) do
  local lhs = "<C-" .. key .. ">"
  keymap.set({ "n", "x" }, lhs, function()
    local win = vim.api.nvim_get_current_win()
    vim.cmd.wincmd(key)
    if vim.api.nvim_get_current_win() ~= win then
      return
    end
    if vim.env.TMUX then
      vim.system({ "tmux", "select-pane", "-t", vim.env.TMUX_PANE, "-" .. dir.tmux })
    elseif vim.env.REX_BLOCK then
      vim.system({ "rex", "focus", dir.rex })
    end
  end, { desc = "Go to " .. dir.rex .. " window or pane" })
  keymap.set("t", lhs, "<C-\\><C-n>" .. lhs, { remap = true, desc = "Go to " .. dir.rex .. " window or pane" })
end

-- clear multicursors (Ctrl-L is taken by pane navigation)
keymap.set("n", "<leader>mc", function()
  local ns = vim.api.nvim_create_namespace("nvim.multicursor")
  vim.api.nvim_buf_clear_namespace(0, ns, 0, -1)
end, { desc = "Clear Multicursors" })
