//go:build js && wasm

package wasmbridge

import (
	"slices"
	"strings"
	"syscall/js"
)

const (
	prodDomain      = "inni.tools"
	prodSubdomain   = ".inni.tools"
	localHostName   = "localhost"
	localHostLoopIP = "127.0.0.1"
)

var allowedExactHosts = []string{prodDomain, localHostName, localHostLoopIP}

func IsAllowedOrigin() bool {
	self := js.Global().Get("self")
	if self.IsUndefined() {
		return false
	}
	location := self.Get("location")
	if location.IsUndefined() {
		return false
	}
	host := strings.ToLower(location.Get("hostname").String())
	return slices.Contains(allowedExactHosts, host) || strings.HasSuffix(host, prodSubdomain)
}
