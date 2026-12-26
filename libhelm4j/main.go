// Package main is the entry point of libhelm4j, a C library that runs Helm
// operations for Java. It converts between C and Go strings. Package rpc does
// the rest.
package main

/*
#include <stdint.h>
#include <stdlib.h>
*/
import "C"

import (
	"log/slog"
	"unsafe"

	"github.com/thiagogcm/libhelm4j/internal/dependency"
	"github.com/thiagogcm/libhelm4j/internal/getrelease"
	"github.com/thiagogcm/libhelm4j/internal/history"
	"github.com/thiagogcm/libhelm4j/internal/install"
	"github.com/thiagogcm/libhelm4j/internal/lint"
	"github.com/thiagogcm/libhelm4j/internal/list"
	"github.com/thiagogcm/libhelm4j/internal/pkg"
	"github.com/thiagogcm/libhelm4j/internal/pull"
	"github.com/thiagogcm/libhelm4j/internal/push"
	"github.com/thiagogcm/libhelm4j/internal/registry"
	"github.com/thiagogcm/libhelm4j/internal/repomgr"
	"github.com/thiagogcm/libhelm4j/internal/rollback"
	"github.com/thiagogcm/libhelm4j/internal/rpc"
	"github.com/thiagogcm/libhelm4j/internal/search"
	"github.com/thiagogcm/libhelm4j/internal/show"
	"github.com/thiagogcm/libhelm4j/internal/status"
	"github.com/thiagogcm/libhelm4j/internal/template"
	"github.com/thiagogcm/libhelm4j/internal/test"
	"github.com/thiagogcm/libhelm4j/internal/uninstall"
	"github.com/thiagogcm/libhelm4j/internal/upgrade"
	"github.com/thiagogcm/libhelm4j/internal/version"
)

var server = rpc.NewServer(map[string]rpc.Operation{
	"version": rpc.Bind(version.Run),

	"release.get":       rpc.Bind(getrelease.Run),
	"release.history":   rpc.Bind(history.Run),
	"release.install":   rpc.Bind(install.Run),
	"release.list":      rpc.Bind(list.Run),
	"release.rollback":  rpc.Bind(rollback.Run),
	"release.status":    rpc.Bind(status.Run),
	"release.test":      rpc.Bind(test.Run),
	"release.uninstall": rpc.Bind(uninstall.Run),
	"release.upgrade":   rpc.Bind(upgrade.Run),

	"chart.buildDependencies":  rpc.Bind(dependency.Build),
	"chart.listDependencies":   rpc.Bind(dependency.List),
	"chart.lint":               rpc.Bind(lint.Run),
	"chart.package":            rpc.Bind(pkg.Run),
	"chart.pull":               rpc.Bind(pull.Run),
	"chart.push":               rpc.Bind(push.Run),
	"chart.searchHub":          rpc.Bind(search.Hub),
	"chart.searchRepositories": rpc.Bind(search.Repositories),
	"chart.show":               rpc.Bind(show.Run),
	"chart.template":           rpc.Bind(template.Run),
	"chart.updateDependencies": rpc.Bind(dependency.Update),

	"repository.add":    rpc.Bind(repomgr.Add),
	"repository.list":   rpc.Bind(repomgr.List),
	"repository.remove": rpc.Bind(repomgr.Remove),
	"repository.update": rpc.Bind(repomgr.Update),

	"registry.login":  rpc.Bind(registry.Login),
	"registry.logout": rpc.Bind(registry.Logout),
})

// Libraries below Helm log outside of any call. Only their warnings are worth a
// line on the standard error stream of the Java process.
func init() {
	slog.SetLogLoggerLevel(slog.LevelWarn)
}

// helm4j_call runs an operation and returns its JSON response, which the caller
// releases with helm4j_free. The caller chooses the number of the call.
//
//export helm4j_call
func helm4j_call(number C.int64_t, operation, request *C.char) *C.char {
	return C.CString(server.Call(int64(number), C.GoString(operation), C.GoString(request)))
}

// helm4j_cancel asks a running call to end early. The call still returns.
//
//export helm4j_cancel
func helm4j_cancel(number C.int64_t) {
	server.Cancel(int64(number))
}

//export helm4j_free
func helm4j_free(response *C.char) {
	C.free(unsafe.Pointer(response))
}

func main() {}
