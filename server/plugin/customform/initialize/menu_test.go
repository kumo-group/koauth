package initialize

import "testing"

func TestMenuEntitiesIncludeManagementAndHiddenWorkspaces(t *testing.T) {
	menus := menuEntities()
	if len(menus) != 5 {
		t.Fatalf("menu count = %d, want 5", len(menus))
	}
	wantComponents := map[string]string{
		"customFormList":        "plugin/customform/view/index.vue",
		"customFormEditor":      "plugin/customform/form/editor.vue",
		"customFormFill":        "plugin/customform/view/fill.vue",
		"customFormSubmissions": "plugin/customform/view/submissions.vue",
	}
	for _, menu := range menus[1:] {
		component, exists := wantComponents[menu.Name]
		if !exists || component != menu.Component {
			t.Fatalf("unexpected menu: %#v", menu)
		}
		if menu.Name != "customFormList" && !menu.Hidden {
			t.Fatalf("workspace menu %s must be hidden", menu.Name)
		}
	}
}
