---
category: 功能修复
---

# 新角色与新账号默认满容器

## 变更

- 新建角色直接写入满档容器：主背包 24、装扮栏 56、角色金库 264；旧角色与缺失状态仍使用原 0/0/8 兜底，避免影响升级券和商城升级逻辑。
- 新账号首次由服务端建档时直接写入满级账户金库：`account_cargo_created=true`、`account_cargo_level=240`。
- 新增存量修复脚本 `deploy/sql/20261218_max_containers.sql`，用于把已有角色和账号刷到满档。

## 验证

- `TestSaveNewCharacterSeedsCSharpDefaultState` 通过，确认新角色初始值为 24/56/264。
- 账号建档相关测试通过。
- SQL 脚本已在 NAS 测试库执行并校验：37 个角色、9 个账号全部满档，缺失检查为 0。
- 正式服已用新镜像完成停服、SQL 修复和启服，服务健康检查正常。
