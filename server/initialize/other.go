package initialize

import (
	"bufio"
	"os"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/pkg/timeutil"
)

func OtherInit() {
	_, err := timeutil.ParseDuration(global.KMA_CONFIG.JWT.ExpiresTime)
	if err != nil {
		panic(err)
	}
	_, err = timeutil.ParseDuration(global.KMA_CONFIG.JWT.BufferTime)
	if err != nil {
		panic(err)
	}

	file, err := os.Open("go.mod")
	if err == nil && global.KMA_CONFIG.AutoCode.Module == "" {
		scanner := bufio.NewScanner(file)
		scanner.Scan()
		global.KMA_CONFIG.AutoCode.Module = strings.TrimPrefix(scanner.Text(), "module ")
	}
}
