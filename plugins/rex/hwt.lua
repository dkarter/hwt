local M = {}

function M.setup(opts)
  local hwt = (opts or {}).hwt or "hwt"

  local function run(ctx, argv, cwd)
    local result, err = rex.exec.session(argv, {
      block = ctx.block_id,
      cwd = cwd,
      env = { REX_BLOCK = ctx.block_id },
      max_bytes = 1024 * 1024,
    })
    if not result then
      error(err)
    end
    if not result.ok then
      error(result.output ~= "" and result.output or "HWT command failed or timed out")
    end
    if result.truncated then
      error("HWT output was truncated")
    end
    return result.output
  end

  local function decode(output)
    local value, err = rex.json.decode(output)
    if not value then
      error("Could not read HWT's response: " .. tostring(err))
    end
    return value
  end

  rex.action {
    name = "hwt_worktrees",
    title = "HWT: Open Worktree…",
    category = "Git",
    run = function(ctx)
      if not ctx.block_id then
        error("Focus a Rex terminal in the repository first")
      end
      local terminal, err = rex.session.describe_block { block_id = ctx.block_id }
      if not terminal then
        error(err)
      end
      if terminal.block.host or terminal.block.creator_name ~= "com.superlogical.terminal" then
        error("Focus a terminal running on this session's host")
      end
      local listing = decode(run(ctx, { hwt, "list" }))
      local items = {}
      for _, row in ipairs(listing.result.worktrees) do
        if row.is_linked_worktree and not row.is_prunable and not row.is_bare then
          items[#items + 1] = {
            id = row.path,
            title = row.branch ~= "" and row.branch or "(detached HEAD)",
            subtitle = row.path,
          }
        end
      end
      if #items == 0 then
        error("This repository has no linked worktrees")
      end
      local path, why, detail = rex.ui.pick { title = "Open worktree", items = items }
      if path then
        local opened = decode(run(ctx, { hwt, "open", "--json", "--cwd", path }, path))
        rex.client.queue("session.select", {
          session_id = opened.rex_session_id,
          window_id = opened.rex_window_id,
        })
      elseif why ~= "cancelled" then
        error(detail or why or "Could not open the worktree picker")
      end
    end,
  }
end

return M
