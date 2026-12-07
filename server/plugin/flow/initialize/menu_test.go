package initialize

import "testing"

// TestFlowWorkDetailMenuButtons 保证实例详情页声明自己的完整按钮集合：
// 任务操作来自 flowTaskButtons，终止实例来自 flowWorkCancel。
// 详情页不能只靠列表菜单的 activeName 解析按钮，否则右上角操作会整体消失。
func TestFlowWorkDetailMenuButtons(t *testing.T) {
	names := map[string]struct{}{}
	found := false
	for _, entity := range menuEntities() {
		if entity.Name != "flowWorkDetail" {
			continue
		}
		found = true
		for _, button := range entity.MenuBtn {
			names[button.Name] = struct{}{}
		}
	}
	if !found {
		t.Fatal("flowWorkDetail 菜单不存在")
	}
	for _, name := range []string{
		"flowTaskComplete", "flowTaskTransfer", "flowTaskAddSign",
		"flowTaskCommentCc", "flowWorkWithdraw", "flowWorkUrge", "flowWorkCancel",
	} {
		if _, exists := names[name]; !exists {
			t.Fatalf("实例详情菜单缺少按钮 %s", name)
		}
	}
}
