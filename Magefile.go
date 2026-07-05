//go:build mage
// +build mage

package main

import (
	// mage:import
	build "github.com/grafana/grafana-plugin-sdk-go/build"
	"github.com/magefile/mage/mg"
)

// BuildAllCompat builds all production targets except linux/arm (32-bit).
// The current DolphinDB api-go dependency has 32-bit int overflow in that target.
func BuildAllCompat() {
	b := build.Build{}
	mg.Deps(b.Windows, b.Darwin)
}

// Default configures the default target.
var Default = BuildAllCompat
