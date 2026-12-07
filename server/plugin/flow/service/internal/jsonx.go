package internal

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"gorm.io/datatypes"
)

func Normalize(raw datatypes.JSON, fallback string) datatypes.JSON {
	if len(raw) == 0 {
		return datatypes.JSON([]byte(fallback))
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || !json.Valid([]byte(trimmed)) {
		return datatypes.JSON([]byte(fallback))
	}
	return datatypes.JSON([]byte(trimmed))
}

func Merge(base datatypes.JSON, patch datatypes.JSON) datatypes.JSON {
	return MustJSON(mergeMapRecursive(jsonToMap(base), jsonToMap(patch)))
}

func MergeWithPrevious(base datatypes.JSON, patch datatypes.JSON) datatypes.JSON {
	merged := jsonToMap(Merge(base, patch))
	latest := jsonToMap(patch)
	if len(latest) > 0 {
		merged["previous"] = latest
	}
	return MustJSON(merged)
}

func MustJSON(value any) datatypes.JSON {
	raw, _ := json.Marshal(value)
	return datatypes.JSON(raw)
}

func ParseNodeOperators(raw datatypes.JSON) map[string][]uint {
	result := map[string][]uint{}
	if len(raw) == 0 {
		return result
	}
	var direct map[string][]uint
	if err := json.Unmarshal(raw, &direct); err == nil {
		for nodeID, ids := range direct {
			result[nodeID] = UniqueUint(ids)
		}
		return result
	}
	var generic map[string]any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return result
	}
	for nodeID, value := range generic {
		switch typed := value.(type) {
		case []any:
			result[nodeID] = UniqueUint(interfaceSliceToUint(typed))
		default:
			if id, ok := anyToUint(typed); ok {
				result[nodeID] = []uint{id}
			}
		}
	}
	return result
}

func ParseUintSlice(raw datatypes.JSON) []uint {
	if len(raw) == 0 {
		return nil
	}
	var direct []uint
	if err := json.Unmarshal(raw, &direct); err == nil {
		return UniqueUint(direct)
	}
	var stringsValue []string
	if err := json.Unmarshal(raw, &stringsValue); err == nil {
		ids := make([]uint, 0, len(stringsValue))
		for _, value := range stringsValue {
			value = strings.TrimSpace(value)
			if value == "" {
				continue
			}
			parsed, err := strconv.ParseUint(value, 10, 64)
			if err == nil {
				ids = append(ids, uint(parsed))
			}
		}
		return UniqueUint(ids)
	}
	var generic []any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil
	}
	return UniqueUint(interfaceSliceToUint(generic))
}

func UniqueUint(ids []uint) []uint {
	if len(ids) == 0 {
		return []uint{}
	}
	set := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		if id != 0 {
			set[id] = struct{}{}
		}
	}
	result := make([]uint, 0, len(set))
	for id := range set {
		result = append(result, id)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func UintSliceJSON(ids []uint) datatypes.JSON {
	return MustJSON(UniqueUint(ids))
}

func jsonToMap(raw datatypes.JSON) map[string]any {
	result := map[string]any{}
	if len(raw) == 0 {
		return result
	}
	_ = json.Unmarshal(raw, &result)
	return result
}

func mergeMapRecursive(base map[string]any, patch map[string]any) map[string]any {
	if base == nil {
		base = map[string]any{}
	}
	for key, value := range patch {
		patchMap, patchIsMap := value.(map[string]any)
		baseMap, baseIsMap := base[key].(map[string]any)
		if patchIsMap {
			if !baseIsMap {
				baseMap = map[string]any{}
			}
			base[key] = mergeMapRecursive(baseMap, patchMap)
			continue
		}
		base[key] = value
	}
	return base
}

func interfaceSliceToUint(values []any) []uint {
	ids := make([]uint, 0, len(values))
	for _, value := range values {
		if id, ok := anyToUint(value); ok {
			ids = append(ids, id)
		}
	}
	return ids
}

func anyToUint(value any) (uint, bool) {
	switch typed := value.(type) {
	case float64:
		if typed < 0 {
			return 0, false
		}
		return uint(typed), true
	case float32:
		if typed < 0 {
			return 0, false
		}
		return uint(typed), true
	case int:
		if typed < 0 {
			return 0, false
		}
		return uint(typed), true
	case int64:
		if typed < 0 {
			return 0, false
		}
		return uint(typed), true
	case uint:
		return typed, true
	case uint64:
		return uint(typed), true
	case string:
		typed = strings.TrimSpace(typed)
		if typed == "" {
			return 0, false
		}
		parsed, err := strconv.ParseUint(typed, 10, 64)
		if err != nil {
			return 0, false
		}
		return uint(parsed), true
	default:
		return 0, false
	}
}
