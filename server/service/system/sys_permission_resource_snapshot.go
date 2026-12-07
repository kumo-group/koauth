package system

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"

	"gorm.io/gorm"
)

func permissionResourceRevision(idx permissionCatalogIndex) string {
	type apiIdentity struct {
		ID           uint
		Path, Method string
	}
	type menuIdentity struct {
		ID, ParentID          uint
		Path, Name, Component string
		Hidden                bool
	}
	type buttonIdentity struct {
		ID, MenuID uint
		Name       string
	}
	manifest := struct {
		APIs    []apiIdentity
		Menus   []menuIdentity
		Buttons []buttonIdentity
	}{APIs: []apiIdentity{}, Menus: []menuIdentity{}, Buttons: []buttonIdentity{}}
	for _, api := range idx.apis {
		manifest.APIs = append(manifest.APIs, apiIdentity{api.ID, api.Path, api.Method})
	}
	for _, menu := range idx.menus {
		manifest.Menus = append(manifest.Menus, menuIdentity{menu.ID, menu.ParentId, menu.Path, menu.Name, menu.Component, menu.Hidden})
	}
	for _, button := range idx.buttons {
		manifest.Buttons = append(manifest.Buttons, buttonIdentity{button.ID, button.SysBaseMenuID, button.Name})
	}
	sort.Slice(manifest.APIs, func(i, j int) bool { return manifest.APIs[i].ID < manifest.APIs[j].ID })
	sort.Slice(manifest.Menus, func(i, j int) bool { return manifest.Menus[i].ID < manifest.Menus[j].ID })
	sort.Slice(manifest.Buttons, func(i, j int) bool { return manifest.Buttons[i].ID < manifest.Buttons[j].ID })
	data, _ := json.Marshal(manifest) // Primitive-only manifest cannot fail to marshal.
	return fmt.Sprintf("v1:%x", sha256.Sum256(data))
}

func validatePermissionResourceRevision(db *gorm.DB, expected string) error {
	idx, err := permissionIndex(db)
	if err != nil {
		return err
	}
	if expected == "" || expected != permissionResourceRevision(idx) {
		return ErrPermissionRevisionConflict
	}
	return nil
}
