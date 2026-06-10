// Copyright 2024 syzkaller project authors. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.

// syz-config-validate validates manager config files against the current syzkaller build.
// It loads each config using mgrconfig.LoadPartialData and validates that all referenced
// syscalls exist in the current build's syscall definitions.
// This is intended to be called by syz-ci after building a new syzkaller revision,
// so that config validation runs against the new code rather than the old binary.
//
// Usage:
//
//	syz-config-validate config1.json [config2.json ...]
package main

import (
	"fmt"
	"os"

	"github.com/google/syzkaller/pkg/mgrconfig"
	"github.com/google/syzkaller/pkg/tool"
)

func main() {
	if len(os.Args) < 2 {
		tool.Failf("usage: syz-config-validate config1.json [config2.json ...]")
	}
	for _, filename := range os.Args[1:] {
		data, err := os.ReadFile(filename)
		if err != nil {
			tool.Failf("failed to read %v: %v", filename, err)
		}
		cfg, err := mgrconfig.LoadPartialData(data)
		if err != nil {
			tool.Failf("config %v: %v", filename, err)
		}
		if _, err := mgrconfig.ParseEnabledSyscalls(cfg.Target, cfg.EnabledSyscalls,
			cfg.DisabledSyscalls, mgrconfig.AnyDescriptions); err != nil {
			tool.Failf("config %v: %v", filename, err)
		}
		fmt.Fprintf(os.Stderr, "config %v: OK\n", filename)
	}
}
