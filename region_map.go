package regionmap

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
)

const (
	x0 = -49985.0
	y0 = -40985.0
	z0 = -24105.0
)

// Region identifies a codex region.
type Region struct {
	ID   int
	Name string
}

// System contains an EDSM system and its region information.
type System struct {
	ID64        uint64
	Name        string
	X           float64
	Y           float64
	Z           float64
	Region      *Region
	BoxelX      float64
	BoxelY      float64
	BoxelZ      float64
	BoxelRegion *Region
}

type regionMapData struct {
	Regions   []*string `json:"regions"`
	RegionMap [][][]int `json:"regionmap"`
}

//go:embed RegionMapData.json
var regionMapJSON []byte

var data = loadRegionMapData()

func loadRegionMapData() regionMapData {
	var result regionMapData
	if err := json.Unmarshal(regionMapJSON, &result); err != nil {
		panic(fmt.Sprintf("regionmap: invalid embedded data: %v", err))
	}
	return result
}

// FindRegion determines the codex region at the supplied coordinates.
func FindRegion(x, _ float64, z float64) *Region {
	px := int(math.Floor((x - x0) * 83 / 4096))
	pz := int(math.Floor((z - z0) * 83 / 4096))

	if px < 0 || pz < 0 || pz >= len(data.RegionMap) {
		return nil
	}

	var regionID int
	var runStart int
	for _, run := range data.RegionMap[pz] {
		if len(run) != 2 {
			panic("regionmap: invalid embedded run-length entry")
		}
		if px < runStart+run[0] {
			regionID = run[1]
			break
		}
		runStart += run[0]
	}

	if regionID <= 0 || regionID >= len(data.Regions) || data.Regions[regionID] == nil {
		return nil
	}

	return &Region{
		ID:   regionID,
		Name: *data.Regions[regionID],
	}
}

// FindRegionForBoxel returns the coordinates of the boxel identified by id64.
func FindRegionForBoxel(id64 uint64) (x, y, z float64) {
	massCode := id64 & 7
	x = float64((((id64>>(30-massCode*2))&(0x3FFF>>massCode))<<massCode)*10) + x0
	y = float64((((id64>>(17-massCode))&(0x1FFF>>massCode))<<massCode)*10) + y0
	z = float64((((id64>>3)&(0x3FFF>>massCode))<<massCode)*10) + z0
	return
}
