-- 2026-12-18 容器满档修复
-- 目标：新角色背包/装扮栏/角色金库满档，新账号账户金库满档。
-- 本脚本只负责存量数据；新角色/新账号的默认值由服务端代码写入。
--
-- 适用：MySQL 8 / MariaDB 10.6+，表前缀为 dnf_。
-- 如果生产库前缀不同，先全局替换 dnf_。
--
-- 执行前必须：
--   1. 备份 dnf_characters、dnf_settings、dnf_setting_values、dnf_accounts、dnf_account_metadata；
--   2. 确认没有正在进行的角色创建/金库升级事务；
--   3. 先在一份数据库副本上演练。
--
-- 本脚本是覆盖式修复：低档位会直接拉到满档，回滚只能依赖备份。

SET NAMES utf8mb4;

START TRANSACTION;

-- 1) 角色容器状态父行（已存在则只刷新时间）
INSERT INTO dnf_settings (scope, updated_at)
SELECT CONCAT('character:', c.character_id, ':container_state'), NOW(6)
FROM dnf_characters c
ON DUPLICATE KEY UPDATE updated_at = VALUES(updated_at);

-- 2) 主背包满档：合法值 0/8/16/24
INSERT INTO dnf_setting_values (scope, entry_key, entry_value)
SELECT CONCAT('character:', c.character_id, ':container_state'), 'main_list_param16', '24'
FROM dnf_characters c
ON DUPLICATE KEY UPDATE entry_value = VALUES(entry_value);

-- 3) 装扮栏满档：合法值 0,7,14,...,56
INSERT INTO dnf_setting_values (scope, entry_key, entry_value)
SELECT CONCAT('character:', c.character_id, ':container_state'), 'avatar_list_param16', '56'
FROM dnf_characters c
ON DUPLICATE KEY UPDATE entry_value = VALUES(entry_value);

-- 4) 角色金库满档：合法值 8+16n，最大 264
INSERT INTO dnf_setting_values (scope, entry_key, entry_value)
SELECT CONCAT('character:', c.character_id, ':container_state'), 'personal_cargo_list_param16', '264'
FROM dnf_characters c
ON DUPLICATE KEY UPDATE entry_value = VALUES(entry_value);

-- 5) 账户金库：创建标记 + 满级 240
INSERT INTO dnf_account_metadata (account_id, entry_key, entry_value)
SELECT a.account_id, 'account_cargo_created', 'true'
FROM dnf_accounts a
ON DUPLICATE KEY UPDATE entry_value = VALUES(entry_value);

INSERT INTO dnf_account_metadata (account_id, entry_key, entry_value)
SELECT a.account_id, 'account_cargo_level', '240'
FROM dnf_accounts a
ON DUPLICATE KEY UPDATE entry_value = VALUES(entry_value);

-- 6) 账户金库金币键：只在缺失时补 0，绝不覆盖已有余额
INSERT IGNORE INTO dnf_account_metadata (account_id, entry_key, entry_value)
SELECT a.account_id, 'account_cargo_gold', '0'
FROM dnf_accounts a;

COMMIT;

-- 验证（按需单独执行）：
-- 角色档位分布
-- SELECT entry_value, COUNT(*) FROM dnf_setting_values
--  WHERE entry_key = 'main_list_param16' GROUP BY entry_value ORDER BY entry_value;
-- SELECT entry_value, COUNT(*) FROM dnf_setting_values
--  WHERE entry_key = 'avatar_list_param16' GROUP BY entry_value ORDER BY entry_value;
-- SELECT entry_value, COUNT(*) FROM dnf_setting_values
--  WHERE entry_key = 'personal_cargo_list_param16' GROUP BY entry_value ORDER BY entry_value;
-- 账户金库档位分布
-- SELECT entry_value, COUNT(*) FROM dnf_account_metadata
--  WHERE entry_key = 'account_cargo_level' GROUP BY entry_value ORDER BY entry_value;
-- 检查是否还有缺失
-- SELECT COUNT(*) FROM dnf_characters c
--  WHERE NOT EXISTS (SELECT 1 FROM dnf_setting_values v
--    WHERE v.scope = CONCAT('character:', c.character_id, ':container_state')
--      AND v.entry_key = 'main_list_param16');
-- SELECT COUNT(*) FROM dnf_accounts a
--  WHERE NOT EXISTS (SELECT 1 FROM dnf_account_metadata m
--    WHERE m.account_id = a.account_id AND m.entry_key = 'account_cargo_level');
