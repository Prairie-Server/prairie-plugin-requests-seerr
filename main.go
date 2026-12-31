// Command prairie-plugin-requests-seerr implements the Prairie request_router.v1
// capability backed by a Seerr (Overseerr/Jellyseerr) instance.
package main

import (
	_ "embed"

	"github.com/prairie-server/prairie-plugin-sdk/pkg/pluginsdk/runtime"

	"github.com/prairie-server/prairie-plugin-requests-seerr/internal/router"
)

var version string

//go:embed manifest.json
var manifestJSON []byte

func main() {
	runtime.ServeManifest(manifestJSON, version, runtime.CapabilityServers{
		RequestRouter: router.New(),
	})
}
