rex.bind("ctrl+a>ctrl+a", "pane.send_key", { key = "ctrl+a" })

rex.bind("ctrl+a>shift+\\", "pane.split", { direction = "right" })
rex.bind("ctrl+a>-", "pane.split", { direction = "down" })

rex.bind("ctrl+a>r", "client.config.reload")

rex.mode("repeat", { exclusive = true })
rex.bind("ctrl+a>ctrl+r", "client.mode.enter", { name = "repeat" })
rex.bind("repeat/enter", "client.mode.exit")
rex.bind("repeat/escape", "client.mode.exit")

rex.bind("ctrl+a>j", "pane.resize", { amount = 5, direction = "down" })
rex.bind("repeat/j", "pane.resize", { amount = 5, direction = "down" })
rex.bind("ctrl+a>k", "pane.resize", { amount = 5, direction = "up" })
rex.bind("repeat/k", "pane.resize", { amount = 5, direction = "up" })
rex.bind("ctrl+a>l", "pane.resize", { amount = 5, direction = "right" })
rex.bind("repeat/l", "pane.resize", { amount = 5, direction = "right" })
rex.bind("ctrl+a>h", "pane.resize", { amount = 5, direction = "left" })
rex.bind("repeat/h", "pane.resize", { amount = 5, direction = "left" })
rex.bind("ctrl+a>m", "pane.zoom")
rex.bind("repeat/m", "pane.zoom")

-- nvim gets these keys itself and calls `rex focus` when it reaches its edge
local function is_nvim(block_id)
  local proc = rex.block.call("com.superlogical.terminal", "process", { block_id = block_id })
  return proc ~= nil and proc.foreground ~= nil and proc.foreground.name == "nvim"
end

for key, direction in pairs({ h = "left", j = "down", k = "up", l = "right" }) do
  rex.bind("ctrl+" .. key, function(ctx)
    if ctx.block_id ~= nil and is_nvim(ctx.block_id) then
      return false
    end
    rex.session.focus_direction({ direction = direction })
    return true
  end)
end

rex.bind("ctrl+a>shift+s", "session.switch")
rex.bind("ctrl+a>c", "client.tab.new")
rex.bind("ctrl+a>n", "client.tab.next")
rex.bind("ctrl+a>p", "client.tab.previous")
rex.bind("ctrl+a>,", "client.tab.rename")
rex.bind("ctrl+a>shift+4", "session.rename")
rex.bind("ctrl+a>v", "pane.copy_mode.enter")
rex.bind("ctrl+a>f", "pane.new_floating")
rex.bind("ctrl+a>shift+c", "session.new")
