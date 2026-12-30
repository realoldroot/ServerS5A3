---
category: 功能修复
---

# 安图恩周次数改为每天 06:00 重置（仅服务端）

## 变更

- 安图恩（团本 mode 1）的周通关次数周期由「每周四 06:00（UTC+8）」改为「每天 06:00（UTC+8）」，卢克（mode 2）与超时空（mode 3）仍按每周四重置。
- 周次数原本是读取时按周期 epoch 惰性比较，因此不新增定时任务、不改 PVF、不改客户端、不改数据库结构；`DNFBRIDGE_RAID_WEEKLY_RESET_HOUR` 仍决定重置小时。
- 键名 `raid_weekly_epoch_v1_1` / `raid_weekly_clears_v1_1` 保持不变，语义由周起点变为周期起点。

## 验证

- `gofmt` 后执行 `go test ./internal/modules/dnf/raid/...` 与 `dnfbridge` 相关用例（`TestWeeklyEpochDailyBoundary`、`TestCurrentRaidWeeklyPolicyAntonDailyOthersWeekly` 及其余周次数回归）。
- 未执行部署与实机验收；上线后需在测试服确认安图恩每天 06:00 刷新、卢克/超时空不变。
- 回滚需成对删除 `raid_weekly_epoch_v1_1` 与 `raid_weekly_clears_v1_1` 两行，否则日模式写入的 epoch 大于周四周期起点会触发状态错误并阻断进入城镇。
