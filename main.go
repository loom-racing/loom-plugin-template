// Command loom-plugin-template is a loom plugin. After "Use this template",
// rename it (see README.md) and replace the example device with your own.
package main

import "github.com/loom-racing/loom/sdk"

// Set at build time by the flake (-X main.version=...).
var version = "dev"

func main() {
	sdk.Serve(sdk.Plugin{
		Name:    "my-device", // TODO: your plugin name
		Version: version,
		Modules: []sdk.ModuleType{{
			Name:        "mydevice.control", // TODO: vendor.device; used in [[module]] type = "..."
			Description: "Example CAN device: keepalive, command and status frames",
			New:         newDevice,
		}},
	})
}
