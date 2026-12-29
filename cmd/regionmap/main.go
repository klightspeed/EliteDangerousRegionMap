package main

import (
	"fmt"
	"os"

	regionmap "github.com/klightspeed/EliteDangerousRegionMap"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s \"System Name\" [...]\n", os.Args[0])
		return
	}

	for _, systemName := range os.Args[1:] {
		systems, err := regionmap.FindRegionsForSystems(systemName)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, system := range systems {
			printSystem(system)
		}
	}
}

func printSystem(system regionmap.System) {
	if system.Region != nil {
		fmt.Printf(
			"System %s at (%v,%v,%v) is in region %d (%s)\n",
			system.Name,
			system.X,
			system.Y,
			system.Z,
			system.Region.ID,
			system.Region.Name,
		)
	} else {
		fmt.Printf(
			"System %s at (%v,%v,%v) is outside the region map\n",
			system.Name,
			system.X,
			system.Y,
			system.Z,
		)
	}

	if system.ID64 == 0 {
		return
	}

	if system.BoxelRegion == nil {
		fmt.Printf(
			"Boxel of system %s at (%v,%v,%v) is outside the region map\n",
			system.Name,
			system.BoxelX,
			system.BoxelY,
			system.BoxelZ,
		)
	} else if system.Region == nil || system.Region.ID != system.BoxelRegion.ID {
		fmt.Printf(
			"Boxel of system %s at (%v,%v,%v) is in region %d (%s)\n",
			system.Name,
			system.BoxelX,
			system.BoxelY,
			system.BoxelZ,
			system.BoxelRegion.ID,
			system.BoxelRegion.Name,
		)
	}
}
