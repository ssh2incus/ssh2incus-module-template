// Package mymodule is an ssh2incus module template.
//
// This file is the only file you need. Rename the package, change [Module.Name],
// implement your logic in [Module.Start] / [Module.Stop], and you are done.
//
// Module types — implement one or more:
//
//   - [module.Starter]        long-lived service; has Start + Stop (this template)
//   - [module.Runner]         background goroutine; block in Run until ctx is cancelled
//   - [module.CommandHandler]  SSH command (/commandname login syntax)
//
// Configuration flags declared in [Module.Options] appear automatically in
// --help output and in the config file. Read them at runtime with
// [ssh2incus/pkg/config2]:
//
//	config2.GetBool("my-module")
//	config2.GetString("my-module-listen")
//
// To include this module in a build, add it to modules.txt (community) or
// modules-enterprise.txt, then regenerate modules/modules.go:
//
//	go run tools/generate-modules.go -modules modules.txt
//
// Full documentation: https://ssh2incus.com/docs/modules
package mymodule

import (
	"context"

	"ssh2incus/pkg/config2"
	"ssh2incus/pkg/module"
)

func init() {
	module.Register(new(Module))
}

// Module is the main type for this ssh2incus module.
// Add fields for any state that must survive across Start/Stop calls
// (e.g. an *http.Server, a channel used to signal background goroutines).
type Module struct{}

// Name returns the unique identifier for this module. It must match the
// module name used in modules.txt and in SetOrder calls.
func (m *Module) Name() string { return "my-module" }

// Options declares the configuration flags this module contributes.
// Flag names are kebab-case; they appear in --help and in the config file.
// Types: module.BooleanType | module.StringType | module.IntegerType | module.DurationType
func (m *Module) Options() []module.Option {
	return []module.Option{
		{
			Name:    "my-module",
			Type:    module.BooleanType,
			Default: false,
			Help:    "enable my-module",
		},
		{
			Name:    "my-module-listen",
			Type:    module.StringType,
			Default: ":9090",
			Help:    `my-module listen address (":port" or "host:port")`,
		},
	}
}

// Start is called once when the server starts, in the order declared by
// module.SetOrder. It must return quickly — start goroutines for any blocking
// work. Return nil to indicate success; a non-nil error aborts the server.
func (m *Module) Start(_ context.Context) error {
	if !config2.GetBool("my-module") {
		return nil // module disabled — nothing to do
	}

	addr := config2.GetString("my-module-listen")
	log.Infof("my-module: starting on %s", addr)

	// start goroutines here

	return nil
}

// Stop is called during graceful shutdown in reverse start order.
// Use ctx to honour the shutdown deadline.
func (m *Module) Stop(_ context.Context) error {
	log.Info("my-module: stopped")
	return nil
}
