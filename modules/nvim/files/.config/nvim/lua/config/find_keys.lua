local M = {}

local prefix = "<leader>s"
local renames = { ["<leader>si"] = "<leader>fI" }

---@param lhs any
function M.is_find(lhs)
  return type(lhs) == "string" and vim.startswith(lhs, "<leader>f")
end

-- Move LazyVim's search keys from <leader>s to <leader>f.
---@param keys table[]
function M.move(keys)
  return vim.tbl_map(function(key)
    local lhs = type(key) == "table" and key[1]
    if type(lhs) ~= "string" or not vim.startswith(lhs, prefix) then
      return key
    end
    local moved = vim.tbl_extend("force", {}, key)
    moved[1] = renames[lhs] or "<leader>f" .. lhs:sub(#prefix + 1)
    return moved
  end, keys)
end

return M
