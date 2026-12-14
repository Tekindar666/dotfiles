local main_mod = "SUPER"

hl.bind("XF86AudioLowerVolume", hl.dsp.exec_cmd("wpctl set-volume @DEFAULT_AUDIO_SINK@ 5%-"))
hl.bind("XF86AudioRaiseVolume", hl.dsp.exec_cmd("wpctl set-volume -l 1 @DEFAULT_AUDIO_SINK@ 5%+"))
hl.bind("XF86AudioPrev", hl.dsp.exec_cmd("playerctl previous"))
hl.bind("XF86AudioNext", hl.dsp.exec_cmd("playerctl next"))
hl.bind("XF86AudioPlay", hl.dsp.exec_cmd("playerctl play-pause"))
hl.bind("XF86MonBrightnessDown", hl.dsp.exec_cmd("ddcutil setvcp 10 - 10"))
hl.bind("XF86MonBrightnessUp", hl.dsp.exec_cmd("ddcutil setvcp 10 + 10"))

hl.bind(main_mod .. " + R", hl.dsp.exec_cmd("handy --toggle-transcription"))
hl.bind(main_mod .. " + P", hl.dsp.exec_cmd([[sh -c 'area=$(slurp) || exit; grim -g "$area" - | wl-copy']]))

hl.bind(main_mod .. " + T", hl.dsp.exec_cmd("ghostty"))
hl.bind(main_mod .. " + B", hl.dsp.exec_cmd("zen-browser"))
hl.bind(main_mod .. " + E", hl.dsp.exec_cmd("nautilus"))
hl.bind(main_mod .. " + SPACE", hl.dsp.exec_cmd("vicinae toggle"))
hl.bind(main_mod .. " + V", hl.dsp.exec_cmd("vicinae deeplink vicinae://launch/clipboard/history"))

hl.bind(main_mod .. " + Q", hl.dsp.window.close())
hl.bind("ALT + F4", hl.dsp.window.close())
hl.bind(main_mod .. " + Y", hl.dsp.window.float({ action = "toggle" }))
hl.bind("ALT + F", hl.dsp.window.fullscreen({ action = "toggle" }))

local directions = {
    { key = "H", direction = "left" },
    { key = "J", direction = "down" },
    { key = "K", direction = "up" },
    { key = "L", direction = "right" },
}

for _, binding in ipairs(directions) do
    hl.bind(main_mod .. " + " .. binding.key, hl.dsp.focus({ direction = binding.direction }))
    hl.bind("ALT + " .. binding.key, hl.dsp.window.swap({ direction = binding.direction }))
end

for number = 1, 9 do
    local workspace = tostring(number)

    hl.bind(main_mod .. " + " .. workspace, hl.dsp.focus({ workspace = workspace }))
    hl.bind("ALT + " .. workspace, hl.dsp.window.move({ workspace = workspace, follow = true }))
end

hl.bind(main_mod .. " + mouse:272", hl.dsp.window.drag(), { mouse = true })
hl.bind(main_mod .. " + mouse:273", hl.dsp.window.resize(), { mouse = true })
