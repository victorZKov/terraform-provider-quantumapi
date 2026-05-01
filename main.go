// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

// terraform-provider-quantumapi is the entrypoint for the QuantumAPI
// Terraform provider, registered with Terraform via go-plugin.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/quantumapi/terraform-provider-quantumapi/internal/provider"
)

// version is set via -ldflags at build time. e.g.:
//
//	go build -ldflags "-X main.version=0.1.0"
var version = "dev"

func main() {
	var debug bool

	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/quantumapi/quantumapi",
		Debug:   debug,
	}

	err := providerserver.Serve(context.Background(), provider.New(version), opts)
	if err != nil {
		log.Fatal(err.Error())
	}
}
