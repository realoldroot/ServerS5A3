package dnfbridge

import (
	"os"
	"sort"
	"strconv"
	"strings"

	"longheng.io/server/internal/modules/dnf/itemusage"
)

// 每周使用次数忽略白名单（运营开关）：
//
//	DNFBRIDGE_ITEM_USAGE_IGNORE_WEEKLY=10162064[,10162065...]
//
// 只对**同时声明了每日上限**（PVF `[total usable count]`）的道具生效：把每周上限
// 整段忽略，剩下的每日上限按既有的每日周期（服务日 06:00，UTC+8）自然重置。
// 于是"每周 N 次"在这件道具上变成"每天最多 N 次"，不需要定时任务、不改 PVF、
// 不改数据库结构，也不动领域包的周期口径。
//
// 为什么放在桥接层而不是 itemusage 领域包：PVF 仍然是权威（FromPVF 的结果不改），
// 这里只是运维按道具覆盖的运行时策略；领域包只认 PVF 声明，不认环境变量。
//
// 线上用例：10162064「魔能吸食阻断装置礼盒」的 PVF 原文是
// `[total usable count] 1` / `[total weekly usable count] 2` /
// `[total weekly usable count reset day] 4`（stackable/10162001/10162064.stk）。
// 运营要求与安图恩一致每天 06:00 重置，所以忽略每周段、保留每天 1 次。
const itemUsageIgnoreWeeklyEnv = "DNFBRIDGE_ITEM_USAGE_IGNORE_WEEKLY"

// currentItemUsageIgnoreWeeklyItems 解析当前进程的白名单。
// 空值、写错或解析不到任何合法 id 都只表示"不忽略任何道具"，不制造新的失败面。
func currentItemUsageIgnoreWeeklyItems() map[uint32]struct{} {
	raw := os.Getenv(itemUsageIgnoreWeeklyEnv)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	items := make(map[uint32]struct{})
	for _, field := range strings.FieldsFunc(raw, func(r rune) bool {
		switch r {
		case ',', ';', ' ', '\t', '\n', '\r':
			return true
		default:
			return false
		}
	}) {
		id, err := strconv.ParseUint(strings.TrimSpace(field), 10, 32)
		if err != nil || id == 0 {
			continue
		}
		items[uint32(id)] = struct{}{}
	}
	if len(items) == 0 {
		return nil
	}
	return items
}

// currentItemUsageIgnoreWeeklyList 是启动日志用的稳定文本（升序、逗号分隔）。
func currentItemUsageIgnoreWeeklyList() string {
	items := currentItemUsageIgnoreWeeklyItems()
	if len(items) == 0 {
		return ""
	}
	ids := make([]uint32, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatUint(uint64(id), 10))
	}
	return strings.Join(parts, ",")
}

// applyCurrentItemUsageIgnoreWeekly 对白名单道具关闭每周次数段。
//
// 只认"每日上限同时存在"的形状：若某道具只有每周上限，忽略它等于变成无上限，
// 这是运维配置错误而不是需求，因此保持 PVF 原样（fail-closed）。
func applyCurrentItemUsageIgnoreWeekly(itemID uint32, definition *itemusage.Definition) *itemusage.Definition {
	if definition == nil || definition.ItemID != itemID || !definition.Weekly || !definition.Daily {
		return definition
	}
	if _, ok := currentItemUsageIgnoreWeeklyItems()[itemID]; !ok {
		return definition
	}
	definition.Weekly = false
	definition.WeeklyLimit = 0
	definition.WeeklyResetDay = 0
	return definition
}
