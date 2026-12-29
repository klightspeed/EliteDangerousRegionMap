package regionmap

import (
	"testing"
)

func TestFindRegion(t *testing.T) {
	tests := []struct {
		name       string
		x, y, z    float64
		wantID     int
		wantName   string
		wantRegion bool
	}{
		{
			name:       "known region",
			x:          0,
			y:          0,
			z:          0,
			wantID:     18,
			wantName:   "Inner Orion Spur",
			wantRegion: true,
		},
		{
			name: "below map",
			x:    -49985,
			y:    0,
			z:    -24105,
		},
		{
			name: "outside map",
			x:    50000,
			y:    0,
			z:    0,
		},
		{
			name: "left of map",
			x:    -50000,
			y:    0,
			z:    0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := FindRegion(test.x, test.y, test.z)
			if !test.wantRegion {
				if got != nil {
					t.Fatalf("FindRegion() = %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("FindRegion() = nil, want a region")
			}
			if got.ID != test.wantID || got.Name != test.wantName {
				t.Errorf("FindRegion() = %+v, want ID %d and name %q", got, test.wantID, test.wantName)
			}
		})
	}
}

func TestFindRegionForBoxel(t *testing.T) {
	const id64 = uint64(1234567890123456789)

	x, y, z := FindRegionForBoxel(id64)
	if x != 102975 || y != 7655 || z != -13225 {
		t.Errorf("FindRegionForBoxel() = (%v, %v, %v), want (102975, 7655, -13225)", x, y, z)
	}
}
