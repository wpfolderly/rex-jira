local binary = os.getenv("HOME") .. "/projects/rex/dist/rex-jira"

local function message(title)
  rex.ui.pick{title = title, items = {"Đóng"}}
end

local function read_settings()
  local result = rex.exec({binary, "--settings-read"}, {timeout = 60})
  if not result or not result.ok then
    message("Không đọc được cấu hình Jira. Kiểm tra rex-jira và quyền truy cập kho thông tin đăng nhập.")
    return nil
  end
  return result.stdout or ""
end

local function configure(current)
  if current == nil then return false end
  local url, email = current:match("^([^\n]+)\n([^\n]+)$")
  local site = rex.ui.input{
    title = "Jira · 1/3 · URL", placeholder = "https://ten-site.atlassian.net",
    value = url or "", confirm = "Tiếp tục"
  }
  if not site then return false end
  local account = rex.ui.input{
    title = "Jira · 2/3 · Email", placeholder = "ban@example.com",
    value = email or "", confirm = "Tiếp tục"
  }
  if not account then return false end
  local same = site:gsub("/$", "") == url and account == email
  local token = rex.ui.input{
    title = "Jira · 3/3 · API token (hiển thị rõ)",
    placeholder = same and "Để trống để giữ token cũ" or "Dán API token",
    confirm = "Kiểm tra và lưu"
  }
  if not token then return false end
  local result = rex.exec({binary, "--settings-save"}, {
    stdin = table.concat({site, account, token}, "\n"), timeout = 90
  })
  if not result or not result.ok then
    local reason = result and result.stderr or ""
    message(reason:match("^[^\r\n]+") or "Không lưu được cấu hình Jira.")
    return false
  end
  return true
end

rex.action{
  name = "jira_settings",
  title = "Jira: Settings",
  run = function(ctx)
    return assert(rex.session.new_split{
      anchor_id = ctx.block_id, direction = "horizontal", side = "after",
      ratio = 0.5, focus = true,
      layout = {block = {
        flavor = "com.superlogical.terminal.shell", label = "jira-settings",
        options = {command = {binary, "--settings"}, interactive = true}
      }}
    })
  end
}

rex.action{
  name = "jira_settings_input",
  title = "Jira: Settings (Rex Input)",
  run = function()
    if configure(read_settings()) then
      message("Đã lưu. Nếu Jira đang mở, nhấn q trong sidebar rồi mở lại.")
    end
  end
}

-- Rex Jira sidebar. The command runs on the session host.
local previous = {}
rex.action{
  name = "jira_toggle",
  title = "Jira: Toggle sidebar",
  run = function(ctx)
    local view = assert(rex.session.view{})
    for _, win in ipairs(view.windows) do
      if win.window_id == view.active_window_id then
        local focused = ctx.block_id or win.focused_block_id
        local other
        local jira
        for _, layer in ipairs(win.layers) do
          for _, block in ipairs(layer.blocks) do
            if block.label == "rex-jira" then
              jira = block.block_id
            elseif not other or block.block_id == previous[win.window_id] then
              other = block.block_id
            end
          end
        end
        if jira then
          if focused ~= jira then previous[win.window_id] = focused end
          return assert(rex.session.focus_block{block_id = focused == jira and other or jira})
        end
        previous[win.window_id] = focused
        return assert(rex.session.new_split{
          anchor_id = focused, direction = "horizontal", side = "after",
          ratio = 0.65, focus = true,
          layout = {block = {
            flavor = "com.superlogical.terminal.shell", label = "rex-jira",
            options = {command = {os.getenv("HOME") .. "/projects/rex/integration/sidebar.sh"}, interactive = true}
          }}
        })
      end
    end
  end
}
rex.bind("cmd+shift+j", "jira_toggle")
