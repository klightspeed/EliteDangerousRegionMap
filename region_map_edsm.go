//go:build !edrm_offline

package regionmap

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

var edsmClient = &http.Client{
	Timeout: 30 * time.Second,
}

// FindRegionsForSystems looks up a system name with EDSM and returns its
// coordinates and region information.
func FindRegionsForSystems(systemName string) ([]System, error) {
	query := url.Values{}
	query.Set("systemName", systemName)
	query.Set("coords", "1")
	query.Set("showId", "1")

	response, err := edsmClient.Get("https://www.edsm.net/api-v1/systems?" + query.Encode())
	if err != nil {
		return nil, fmt.Errorf("regionmap: query EDSM: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("regionmap: EDSM returned %s", response.Status)
	}

	var found []struct {
		ID64   uint64 `json:"id64"`
		Name   string `json:"name"`
		Coords *struct {
			X float64 `json:"x"`
			Y float64 `json:"y"`
			Z float64 `json:"z"`
		} `json:"coords"`
	}
	if err := json.NewDecoder(response.Body).Decode(&found); err != nil {
		return nil, fmt.Errorf("regionmap: decode EDSM response: %w", err)
	}

	systems := make([]System, 0, len(found))
	for _, result := range found {
		system := System{
			ID64: result.ID64,
			Name: result.Name,
		}
		if result.Coords != nil {
			system.X = result.Coords.X
			system.Y = result.Coords.Y
			system.Z = result.Coords.Z
			system.Region = FindRegion(system.X, system.Y, system.Z)
		}
		if result.ID64 != 0 {
			system.BoxelX, system.BoxelY, system.BoxelZ = FindRegionForBoxel(result.ID64)
			system.BoxelRegion = FindRegion(system.BoxelX, system.BoxelY, system.BoxelZ)
		}
		systems = append(systems, system)
	}

	return systems, nil
}
