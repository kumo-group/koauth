package service

import (
	jsonx "github.com/kumo-group/koauth/plugin/flow/service/internal"
	"gorm.io/datatypes"
)

func normalizeJSON(raw datatypes.JSON, fallback string) datatypes.JSON {
	return jsonx.Normalize(raw, fallback)
}

func mergeAttr(base datatypes.JSON, patch datatypes.JSON) datatypes.JSON {
	return jsonx.Merge(base, patch)
}

func mergeAttrWithPrevious(base datatypes.JSON, patch datatypes.JSON) datatypes.JSON {
	return jsonx.MergeWithPrevious(base, patch)
}

func mustJSON(value any) datatypes.JSON {
	return jsonx.MustJSON(value)
}

func parseNodeOperators(raw datatypes.JSON) map[string][]uint {
	return jsonx.ParseNodeOperators(raw)
}

func parseUintSlice(raw datatypes.JSON) []uint {
	return jsonx.ParseUintSlice(raw)
}

func uniqueUint(ids []uint) []uint {
	return jsonx.UniqueUint(ids)
}

func uintSliceJSON(ids []uint) datatypes.JSON {
	return jsonx.UintSliceJSON(ids)
}
