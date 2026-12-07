package system

import "testing"

func TestNewInitHandlerSupportsDomesticDatabases(t *testing.T) {
	tests := []struct {
		dbType string
		assert func(TypedDBInitHandler) bool
	}{
		{dbType: "dm", assert: func(handler TypedDBInitHandler) bool {
			_, ok := handler.(*DmInitHandler)
			return ok
		}},
		{dbType: "kingbase", assert: func(handler TypedDBInitHandler) bool {
			_, ok := handler.(*KingbaseInitHandler)
			return ok
		}},
	}

	for _, tt := range tests {
		t.Run(tt.dbType, func(t *testing.T) {
			handler, selectedType := newInitHandler(tt.dbType)
			if !tt.assert(handler) {
				t.Fatalf("newInitHandler(%q) returned %T", tt.dbType, handler)
			}
			if selectedType != tt.dbType {
				t.Fatalf("newInitHandler(%q) selected %q", tt.dbType, selectedType)
			}
		})
	}
}
