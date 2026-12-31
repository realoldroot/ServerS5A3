---
category: 功能修复
---

# 魔能吸食阻断装置礼盒：每周使用次数改为每天 06:00 重置（仅服务端）

## 变更

- 新增运行时白名单开关 `DNFBRIDGE_ITEM_USAGE_IGNORE_WEEKLY`（逗号分隔道具 id）：
  白名单里的道具忽略 PVF 的每周使用次数段，仅保留 `[total usable count]` 每日上限，
  于是按既有的每日周期（服务日 06:00，UTC+8）自然重置，不新增定时任务、不改 PVF、
  不改数据库结构。
- 线上目标道具：`10162064`「魔能吸食阻断装置礼盒」（PVF 原文 `[total usable count] 1`、
  `[total weekly usable count] 2`、`[total weekly usable count reset day] 4`），
  配置后由「每天 1 次 / 每周 2 次」变为「每天 1 次、每天 06:00 重置」。
- 只对同时声明了每日上限的道具生效：只有每周上限的道具保持 PVF 原样（fail-closed，
  避免忽略后变成无上限）。
- 使用路径（`resolveCurrentItemUsageDefinition`）与 op541 使用次数投影
  （`buildCurrentItemUsageBodies`）走同一覆盖函数，客户端看到的次数与服务端判定一致。
- 启动日志新增 `item_usage_ignore_weekly=<ids>`，便于核对当次进程生效的白名单。

## 验证

- `gofmt`、`go vet ./internal/services/dnfbridge`。
- `go test ./internal/services/dnfbridge -run "ItemUsage|FatiguePotionUsage" -count=1`：
  新增 `TestItemUsageIgnoreWeeklyPolicy`、`TestItemUsageIgnoreWeeklyUnsetChangesNothing`、
  `TestItemUsageIgnoreWeeklyResolverDropsWeekly`、`TestItemUsageIgnoreWeeklyDropsWeeklyProjection`。
- Linux（amd64）`go build ./cmd/server/dnf90` 通过。
- 未部署、未改线上数据：线上手工清零 weekly 计数后的实机测试已由运营确认第 3 次可正常使用，
  说明客户端没有本地拦截。

## 回滚

- 清空 `DNFBRIDGE_ITEM_USAGE_IGNORE_WEEKLY` 即回到 PVF 原口径（每周 2 次）。
- 存量 `item_usage_weekly_item_<id>_period/_used` 仍是原每周键，回滚不会触发
  `ErrClock`（周期值未被改写），最多回到「本周已用完」。
