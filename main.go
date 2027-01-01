package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"terraform-provider-dbackup/internal/provider"
)

// GoReleaser sets these for tagged builds. Keep the local mirror defaults for development.
var (
	version = "dev"
	address = "registry.terraform.io/local/dbackup"
)

func main() {
	debug := flag.Bool("debug", false, "Run with debugger attachment support")
	flag.Parse()
	err := providerserver.Serve(context.Background(), provider.New(version), providerserver.ServeOpts{
		Address:         address,
		ProtocolVersion: 6,
		Debug:           *debug,
	})
	if err != nil {
		log.Fatal(err)
	}
}
