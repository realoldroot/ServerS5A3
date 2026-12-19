---
category: 功能修复
---

# 部署生成器支持 GM 编辑保护开关

## 变更

- `deploy/docker/manage.py` 的 `RUNTIME_COMPATIBILITY_VALUES` 白名单加入 `DNFBRIDGE_GM_EDIT_PROTECTION`（取值 `true`/`false`/`on`/`off`），允许通过 `instance.json` 的 `runtime_compatibility` 开启账号与角色编辑保护。
- 未开启该开关的部署，游戏侧 `account_edit_status` / `character_edit_status` 返回 `account edit protection unavailable`，GM 网关统一映射为 503「暂时无法取得账号编辑状态」，冒险团改名、金币、邮件、容器、任务等编辑操作全部无法提交。

## 验证

- `python -m unittest discover -s deploy/docker -p "test_*.py"` 通过。
- 正式服 `instance.json` 加入 `"DNFBRIDGE_GM_EDIT_PROTECTION": "true"` 后重新执行 `prepare`，`server.env` 仅新增该一行，`compose.json` 无变化。
- 重建游戏容器后 `account_edit_status`、`character_edit_status` 均返回 `ok:true`，服务健康检查正常。
