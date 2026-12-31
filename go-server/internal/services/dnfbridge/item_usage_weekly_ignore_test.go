package dnfbridge

import (
	"testing"
	"time"

	"longheng.io/server/internal/modules/dnf/itemusage"
)

func TestItemUsageIgnoreWeeklyPolicy(t *testing.T) {
	t.Setenv(itemUsageIgnoreWeeklyEnv, "10162064, 0, abc, 10162065;10162064")
	if got := currentItemUsageIgnoreWeeklyList(); got != "10162064,10162065" {
		t.Fatalf("list=%q", got)
	}
	listed := itemusage.Definition{ItemID: 10162064, Daily: true, DailyLimit: 1, Weekly: true, WeeklyLimit: 2, WeeklyResetDay: time.Thursday}
	got := applyCurrentItemUsageIgnoreWeekly(10162064, &listed)
	if got.Weekly || got.WeeklyLimit != 0 || got.WeeklyResetDay != 0 || !got.Daily || got.DailyLimit != 1 {
		t.Fatalf("listed definition=%+v", *got)
	}
	other := itemusage.Definition{ItemID: 500, Daily: true, DailyLimit: 1, Weekly: true, WeeklyLimit: 2, WeeklyResetDay: time.Thursday}
	if !applyCurrentItemUsageIgnoreWeekly(500, &other).Weekly {
		t.Fatal("unlisted item lost its weekly limit")
	}
	// 只有每周上限的道具保持 fail-closed：忽略每周段等于变成无上限。
	weeklyOnly := itemusage.Definition{ItemID: 10162065, Weekly: true, WeeklyLimit: 2, WeeklyResetDay: time.Thursday}
	if !applyCurrentItemUsageIgnoreWeekly(10162065, &weeklyOnly).Weekly {
		t.Fatal("weekly-only item must keep its weekly limit")
	}
}

func TestItemUsageIgnoreWeeklyUnsetChangesNothing(t *testing.T) {
	t.Setenv(itemUsageIgnoreWeeklyEnv, "")
	if items := currentItemUsageIgnoreWeeklyItems(); items != nil {
		t.Fatalf("items=%v", items)
	}
	def := itemusage.Definition{ItemID: 10162064, Daily: true, DailyLimit: 1, Weekly: true, WeeklyLimit: 2, WeeklyResetDay: time.Thursday}
	if !applyCurrentItemUsageIgnoreWeekly(10162064, &def).Weekly {
		t.Fatal("empty whitelist must keep the PVF weekly limit")
	}
}

func TestItemUsageIgnoreWeeklyResolverDropsWeekly(t *testing.T) {
	t.Setenv(itemUsageIgnoreWeeklyEnv, "500")
	source := bridgePVFSource{
		"stackable/test/500.stk": "[stackable type]\n`[booster]`\n[total usable count]\n1\n[total weekly usable count]\n2\n[total weekly usable count reset day]\n4\n",
	}
	catalog := &pvfDungeonDropCatalog{source: source, itemCache: map[uint32]dungeonDropItemDefinition{
		500: {ItemID: 500, Kind: dungeonDropItemStackable, PVFPath: "stackable/test/500.stk"},
	}}
	d, err := resolveCurrentItemUsageDefinition(catalog, 500)
	if err != nil || d == nil {
		t.Fatalf("resolve=%+v err=%v", d, err)
	}
	if !d.Daily || d.DailyLimit != 1 || d.Weekly || d.WeeklyLimit != 0 || d.WeeklyResetDay != 0 {
		t.Fatalf("definition=%+v", *d)
	}
}

func TestItemUsageIgnoreWeeklyDropsWeeklyProjection(t *testing.T) {
	now := time.Date(2026, 10, 22, 8, 0, 0, 0, time.UTC)
	t.Setenv(itemUsageIgnoreWeeklyEnv, "500")
	catalog, source := fatiguePotionUsageTestDefinitions(416, 500)
	source[catalog[500].PVFPath] = "[stackable type]\n`[booster]`\n[total usable count]\n1\n[total weekly usable count]\n2\n[total weekly usable count reset day]\n4\n"
	c, inv := fatiguePotionUsageTestPlayer(now, nil, nil)
	d := itemusage.Definition{ItemID: 500, GroupID: -1, Daily: true, DailyLimit: 1, Weekly: true, WeeklyLimit: 2, WeeklyResetDay: time.Thursday}
	if err := itemusage.Consume(&c, d, now); err != nil {
		t.Fatal(err)
	}
	// 现场形状：本周已用满 2 次。
	c.Stats["item_usage_weekly_item_500_used"] = 2
	bodies, ok := buildCurrentItemUsageBodies(c, *inv, now, catalog, source)
	if !ok {
		t.Fatal("missing item usage history")
	}
	daily, weekly := decodeItemUsagePages(t, bodies)
	if _, exists := weekly[500]; exists {
		t.Fatalf("weekly projection kept: %v", weekly)
	}
	if daily[500] != 1 {
		t.Fatalf("daily=%v", daily)
	}
}
