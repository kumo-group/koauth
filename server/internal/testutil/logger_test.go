package testutil

import (
	"testing"

	"github.com/kumo-group/koauth/core/global"
	"go.uber.org/zap"
)

func TestInitNopLogger_SetsWhenNil(t *testing.T) {
	// 保存并清理全局状态
	old := global.KMA_LOG
	global.KMA_LOG = nil
	t.Cleanup(func() { global.KMA_LOG = old })

	logger := InitNopLogger()
	if logger == nil {
		t.Fatal("InitNopLogger 返回 nil")
	}
	if global.KMA_LOG == nil {
		t.Fatal("InitNopLogger 未设置 global.KMA_LOG")
	}
	if global.KMA_LOG != logger {
		t.Fatal("global.KMA_LOG 与返回值不一致")
	}
}

func TestInitNopLogger_Idempotent(t *testing.T) {
	old := global.KMA_LOG
	t.Cleanup(func() { global.KMA_LOG = old })

	// 先放一个非 nil 的 logger（不一定是 nop）
	first := zap.NewNop()
	global.KMA_LOG = first

	got := InitNopLogger()
	if got != first {
		t.Fatal("InitNopLogger 在 KMA_LOG 非 nil 时不应覆盖")
	}
}
