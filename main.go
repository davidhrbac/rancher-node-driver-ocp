package main

import (
	"os"

	"github.com/docker/machine/libmachine/drivers/plugin"
	"rancher-node-driver-ocp/pkg/driver"
)

func main() {
	driverName := os.Getenv("DRIVER_NAME")
	if driverName == "" {
		driverName = "ocp"
	}

	plugin.RegisterDriver(driver.NewDriver(driverName))
}
