//go:build android

package sysstat

import "testing"

func TestSampleDiskResolvesRootToHomeOnAndroid(t *testing.T) {
	for _, input := range []string{"/", ""} {
		var snap Snapshot
		sampleDisk(&snap, input)
		if !snap.DiskOK || snap.DiskTotal == 0 {
			t.Fatalf("sampleDisk(%q) = %+v, want readable home partition", input, snap)
		}
		// The read-only Android root partition reports 0 available bytes, whereas
		// /data (under HOME) exposes user storage capacity.
		if snap.DiskAvailable == 0 && snap.DiskPercent == 100 {
			t.Fatalf("sampleDisk(%q) appears to have sampled read-only root: %+v", input, snap)
		}
	}
}
