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

	"github.com/thiagogcm/libhelm4j/internal/chart"
	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/release"
	"github.com/thiagogcm/libhelm4j/internal/repository"
	"github.com/thiagogcm/libhelm4j/internal/rpc"
)

var server = rpc.NewServer(map[string]rpc.Operation{
	"version": rpc.Bind(helm.Version),

	"release.computedValues": rpc.Bind(release.ComputedValues),
	"release.get":            rpc.Bind(release.Get),
	"release.history":        rpc.Bind(release.History),
	"release.install":        rpc.Bind(release.Install),
	"release.list":           rpc.Bind(release.List),
	"release.rollback":       rpc.Bind(release.Rollback),
	"release.test":           rpc.Bind(release.Test),
	"release.uninstall":      rpc.Bind(release.Uninstall),
	"release.upgrade":        rpc.Bind(release.Upgrade),

	"chart.buildDependencies":  rpc.Bind(chart.BuildDependencies),
	"chart.inspect":            rpc.Bind(chart.Inspect),
	"chart.lint":               rpc.Bind(chart.Lint),
	"chart.package":            rpc.Bind(chart.Package),
	"chart.pull":               rpc.Bind(chart.Pull),
	"chart.push":               rpc.Bind(chart.Push),
	"chart.searchHub":          rpc.Bind(chart.SearchHub),
	"chart.searchRepositories": rpc.Bind(chart.SearchRepositories),
	"chart.template":           rpc.Bind(chart.Template),
	"chart.updateDependencies": rpc.Bind(chart.UpdateDependencies),

	"repository.add":    rpc.BindAction(repository.Add),
	"repository.list":   rpc.Bind(repository.List),
	"repository.remove": rpc.BindAction(repository.Remove),
	"repository.update": rpc.Bind(repository.Update),

	"registry.login":  rpc.BindAction(repository.Login),
	"registry.logout": rpc.BindAction(repository.Logout),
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
