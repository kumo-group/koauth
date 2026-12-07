package system

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/request"
	"github.com/kumo-group/koauth/model/system"
	"gorm.io/gorm"
)

//@author: [piexlmax](https://github.com/piexlmax)
//@function: CreateSysDictionary
//@description: 创建字典数据
//@param: sysDictionary model.SysDictionary
//@return: err error

type DictionaryService struct{}

var DictionaryServiceApp = new(DictionaryService)

func (dictionaryService *DictionaryService) CreateSysDictionary(ctx context.Context, sysDictionary system.SysDictionary) (system.SysDictionary, error) {
	if (!errors.Is(global.KMA_DB.WithContext(ctx).First(&system.SysDictionary{}, "type = ?", sysDictionary.Type).Error, gorm.ErrRecordNotFound)) {
		return system.SysDictionary{}, errors.New("存在相同的type，不允许创建")
	}
	// Create 会把自增主键回写进 sysDictionary,直接返回创建后的实体(含 ID),免去调用方二次回查
	err := global.KMA_DB.WithContext(ctx).Create(&sysDictionary).Error
	return sysDictionary, err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: DeleteSysDictionary
//@description: 删除字典数据
//@param: sysDictionary model.SysDictionary
//@return: err error

func (dictionaryService *DictionaryService) DeleteSysDictionary(ctx context.Context, sysDictionary system.SysDictionary) (err error) {
	err = global.KMA_DB.WithContext(ctx).Where("id = ?", sysDictionary.ID).Preload("SysDictionaryDetails").First(&sysDictionary).Error
	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("请不要搞事")
	}
	if err != nil {
		return err
	}
	err = global.KMA_DB.WithContext(ctx).Delete(&sysDictionary).Error
	if err != nil {
		return err
	}

	if sysDictionary.SysDictionaryDetails != nil {
		return global.KMA_DB.WithContext(ctx).Where("sys_dictionary_id=?", sysDictionary.ID).Delete(sysDictionary.SysDictionaryDetails).Error
	}
	return
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: UpdateSysDictionary
//@description: 更新字典数据
//@param: sysDictionary *model.SysDictionary
//@return: err error

func (dictionaryService *DictionaryService) UpdateSysDictionary(ctx context.Context, sysDictionary *system.SysDictionary) (err error) {
	var dict system.SysDictionary
	sysDictionaryMap := map[string]interface{}{
		"Name":     sysDictionary.Name,
		"Type":     sysDictionary.Type,
		"Status":   sysDictionary.Status,
		"Desc":     sysDictionary.Desc,
		"ParentID": sysDictionary.ParentID,
	}
	err = global.KMA_DB.WithContext(ctx).Where("id = ?", sysDictionary.ID).First(&dict).Error
	if err != nil {
		logger.WithCtx(ctx).Mod("biz").Debug(err.Error())
		return errors.New("查询字典数据失败")
	}
	if dict.Type != sysDictionary.Type {
		if !errors.Is(global.KMA_DB.WithContext(ctx).First(&system.SysDictionary{}, "type = ?", sysDictionary.Type).Error, gorm.ErrRecordNotFound) {
			return errors.New("存在相同的type，不允许创建")
		}
	}

	// 检查是否会形成循环引用
	if sysDictionary.ParentID != nil && *sysDictionary.ParentID != 0 {
		if err := dictionaryService.checkCircularReference(ctx, sysDictionary.ID, *sysDictionary.ParentID); err != nil {
			return err
		}
	}

	err = global.KMA_DB.WithContext(ctx).Model(&dict).Updates(sysDictionaryMap).Error
	return err
}

//@author: [piexlmax](https://github.com/piexlmax)
//@function: GetSysDictionary
//@description: 根据id或者type获取字典单条数据
//@param: Type string, Id uint
//@return: err error, sysDictionary model.SysDictionary

func (dictionaryService *DictionaryService) GetSysDictionary(ctx context.Context, Type string, Id uint, status *bool) (sysDictionary system.SysDictionary, err error) {
	var flag = false
	if status == nil {
		flag = true
	} else {
		flag = *status
	}
	err = global.KMA_DB.WithContext(ctx).Where("(type = ? OR id = ?) and status = ?", Type, Id, flag).Preload("SysDictionaryDetails", func(db *gorm.DB) *gorm.DB {
		return db.Where("status = ? and deleted_at is null", true).Order("sort")
	}).First(&sysDictionary).Error
	return
}

//@author: [piexlmax](https://github.com/piexlmax)
//@author: [SliverHorn](https://github.com/SliverHorn)
//@function: GetSysDictionaryInfoList
//@description: 分页获取字典列表
//@param: info request.SysDictionarySearch
//@return: err error, list interface{}, total int64

func (dictionaryService *DictionaryService) GetSysDictionaryInfoList(ctx context.Context, req request.SysDictionarySearch) (list interface{}, err error) {
	var sysDictionarys []system.SysDictionary
	query := global.KMA_DB.WithContext(ctx)
	if req.Name != "" {
		query = query.Where("name LIKE ? OR type LIKE ?", "%"+req.Name+"%", "%"+req.Name+"%")
	}
	// 预加载子字典
	query = query.Preload("Children")
	err = query.Find(&sysDictionarys).Error
	return sysDictionarys, err
}

//@function: GetSysDictionaryListWithDetails
//@description: 一次性返回字典列表及其字典项明细,避免调用方逐条拉取明细造成 N+1。
//             明细不在 SQL 层按 status 过滤(按 sort 排序全量返回),是否包含禁用项交由调用方决定。
//@param: name string
//@return: list []system.SysDictionary, err error

func (dictionaryService *DictionaryService) GetSysDictionaryListWithDetails(ctx context.Context, name string) (list []system.SysDictionary, err error) {
	query := global.KMA_DB.WithContext(ctx)
	if name != "" {
		query = query.Where("name LIKE ? OR type LIKE ?", "%"+name+"%", "%"+name+"%")
	}
	err = query.Preload("SysDictionaryDetails", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort")
	}).Find(&list).Error
	return list, err
}

// checkCircularReference 检查是否会形成循环引用
func (dictionaryService *DictionaryService) checkCircularReference(ctx context.Context, currentID uint, parentID uint) error {
	if currentID == parentID {
		return errors.New("不能将字典设置为自己的父级")
	}

	// 递归检查父级链条
	var parent system.SysDictionary
	err := global.KMA_DB.WithContext(ctx).Where("id = ?", parentID).First(&parent).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil // 父级不存在，允许设置
		}
		return err
	}

	// 如果父级还有父级，继续检查
	if parent.ParentID != nil && *parent.ParentID != 0 {
		return dictionaryService.checkCircularReference(ctx, currentID, *parent.ParentID)
	}

	return nil
}

//@author: [pixelMax]
//@function: ExportSysDictionary
//@description: 导出字典JSON（包含字典详情）
//@param: id uint
//@return: exportData map[string]interface{}, err error

func (dictionaryService *DictionaryService) ExportSysDictionary(ctx context.Context, id uint) (exportData map[string]interface{}, err error) {
	var dictionary system.SysDictionary
	// 查询字典及其所有详情
	err = global.KMA_DB.WithContext(ctx).Where("id = ?", id).Preload("SysDictionaryDetails", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort")
	}).First(&dictionary).Error
	if err != nil {
		return nil, err
	}

	// 清空字典详情中的ID、创建时间、更新时间等字段
	var cleanDetails []map[string]interface{}
	for _, detail := range dictionary.SysDictionaryDetails {
		cleanDetail := map[string]interface{}{
			"id":       detail.ID,
			"label":    detail.Label,
			"value":    detail.Value,
			"extend":   detail.Extend,
			"status":   detail.Status,
			"sort":     detail.Sort,
			"parentID": detail.ParentID,
			"level":    detail.Level,
			"path":     detail.Path,
		}
		cleanDetails = append(cleanDetails, cleanDetail)
	}

	// 构造导出数据
	exportData = map[string]interface{}{
		"name":                 dictionary.Name,
		"type":                 dictionary.Type,
		"status":               dictionary.Status,
		"desc":                 dictionary.Desc,
		"sysDictionaryDetails": cleanDetails,
	}

	return exportData, nil
}

// importDictionaryNode 表示导入过程中的一个字典详情节点。
// key 用于关联父子关系：带原始 ID 的节点用 "id:<n>"，嵌套结构中无 ID 的节点用 "seq:<n>"。
type importDictionaryNode struct {
	detail      system.SysDictionaryDetail
	key         string
	parentKey   string
	parentIndex int
	newID       uint
	level       int
	path        string
	resolved    bool
}

func importDictionaryNodeKey(id uint, index int) string {
	if id > 0 {
		return "id:" + strconv.FormatUint(uint64(id), 10)
	}
	return "seq:" + strconv.Itoa(index)
}

// collectImportDictionaryNodes 把平铺（带 parentID）和嵌套（children）两种导入格式
// 统一展开成节点列表，展开顺序保证父节点一定排在子节点之前。
func collectImportDictionaryNodes(details []system.SysDictionaryDetail) []importDictionaryNode {
	nodes := make([]importDictionaryNode, 0, len(details))
	var walk func(items []system.SysDictionaryDetail, parentKey string)
	walk = func(items []system.SysDictionaryDetail, parentKey string) {
		for _, item := range items {
			key := importDictionaryNodeKey(item.ID, len(nodes))
			nodeParentKey := parentKey
			// 嵌套结构的父级优先；平铺结构才回退到 parentID。
			if nodeParentKey == "" && item.ParentID != nil && *item.ParentID > 0 {
				nodeParentKey = importDictionaryNodeKey(*item.ParentID, 0)
			}
			nodes = append(nodes, importDictionaryNode{
				detail:      item,
				key:         key,
				parentKey:   nodeParentKey,
				parentIndex: -1,
			})
			walk(item.Children, key)
		}
	}
	walk(details, "")
	return nodes
}

// linkImportDictionaryParents 把 parentKey 解析成节点下标，找不到父级时按根节点处理。
func linkImportDictionaryParents(nodes []importDictionaryNode) {
	indexByKey := make(map[string]int, len(nodes))
	for index := range nodes {
		if _, exists := indexByKey[nodes[index].key]; !exists {
			indexByKey[nodes[index].key] = index
		}
	}
	for index := range nodes {
		if nodes[index].parentKey == "" {
			continue
		}
		parentIndex, exists := indexByKey[nodes[index].parentKey]
		if !exists || parentIndex == index {
			continue
		}
		nodes[index].parentIndex = parentIndex
	}
}

// resolveImportDictionaryNode 依据新分配的父级 ID 计算层级与路径，
// 与单条创建/更新详情时的 level/path 语义保持一致。
func resolveImportDictionaryNode(nodes []importDictionaryNode, index int, visiting []bool) {
	node := &nodes[index]
	if node.resolved {
		return
	}
	if visiting[index] {
		// 防御循环引用：断开父级，按根节点处理。
		node.parentIndex = -1
		node.resolved = true
		return
	}
	visiting[index] = true
	if node.parentIndex >= 0 {
		resolveImportDictionaryNode(nodes, node.parentIndex, visiting)
		// 父级可能在循环检测中被断开。
		if node.parentIndex >= 0 {
			parent := nodes[node.parentIndex]
			node.level = parent.level + 1
			parentID := strconv.FormatUint(uint64(parent.newID), 10)
			if parent.path == "" {
				node.path = parentID
			} else {
				node.path = parent.path + "," + parentID
			}
		}
	}
	visiting[index] = false
	node.resolved = true
}

// @author: [pixelMax]
// @function: ImportSysDictionary
// @description: 导入字典JSON（包含字典详情），支持平铺 parentID 与嵌套 children 两种树结构
// @param: jsonStr string
// @return: err error
func (dictionaryService *DictionaryService) ImportSysDictionary(ctx context.Context, jsonStr string) error {
	// 直接解析到 SysDictionary 结构体
	var importData system.SysDictionary
	if err := json.Unmarshal([]byte(jsonStr), &importData); err != nil {
		return errors.New("JSON 格式错误: " + err.Error())
	}

	// 验证必填字段
	if importData.Name == "" {
		return errors.New("字典名称不能为空")
	}
	if importData.Type == "" {
		return errors.New("字典类型不能为空")
	}

	// 检查字典类型是否已存在
	if !errors.Is(global.KMA_DB.WithContext(ctx).First(&system.SysDictionary{}, "type = ?", importData.Type).Error, gorm.ErrRecordNotFound) {
		return errors.New("存在相同的type，不允许导入")
	}

	// 创建字典（清空导入数据的ID和时间戳）
	dictionary := system.SysDictionary{
		Name:   importData.Name,
		Type:   importData.Type,
		Status: importData.Status,
		Desc:   importData.Desc,
	}

	nodes := collectImportDictionaryNodes(importData.SysDictionaryDetails)
	linkImportDictionaryParents(nodes)

	// 开启事务
	return global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 创建字典
		if err := tx.Create(&dictionary).Error; err != nil {
			return err
		}

		// 第一遍：创建所有详情记录，父级关系与 level/path 在后续步骤统一重算。
		for index := range nodes {
			detail := nodes[index].detail
			if strings.TrimSpace(detail.Label) == "" || strings.TrimSpace(detail.Value) == "" {
				continue
			}
			detailRecord := system.SysDictionaryDetail{
				Label:           detail.Label,
				Value:           detail.Value,
				Extend:          detail.Extend,
				Status:          detail.Status,
				Sort:            detail.Sort,
				SysDictionaryID: int(dictionary.ID),
			}
			if err := tx.Create(&detailRecord).Error; err != nil {
				return err
			}
			nodes[index].newID = detailRecord.ID
		}

		// 父级被判为无效（必填字段为空）时，子节点按根节点处理。
		for index := range nodes {
			if nodes[index].parentIndex >= 0 && nodes[nodes[index].parentIndex].newID == 0 {
				nodes[index].parentIndex = -1
			}
		}

		// 第二遍：按树关系回填 parent_id、level 和 path。
		visiting := make([]bool, len(nodes))
		for index := range nodes {
			resolveImportDictionaryNode(nodes, index, visiting)
		}
		for index := range nodes {
			node := nodes[index]
			if node.newID == 0 || node.parentIndex < 0 {
				continue
			}
			if err := tx.Model(&system.SysDictionaryDetail{}).
				Where("id = ?", node.newID).
				Updates(map[string]interface{}{
					"parent_id": nodes[node.parentIndex].newID,
					"level":     node.level,
					"path":      node.path,
				}).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
