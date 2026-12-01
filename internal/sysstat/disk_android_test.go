//go:build android

package sysstat

import "testing"

func TestSampleDiskResolvesRootToHomeOnAndroid(t *testing.T) {
	var snap Snapshot
	sampleDisk(&snap, "/")
	if !snap.DiskOK || snap.DiskTotal == 0 {
		t.Fatalf("sampleDisk(\"/\") = %+v, want readable home partition", snap)
	}
	// The read-only Android root partition reports 0 available bytes, whereas
	// /data (under HOME) exposes user storage capacity.
	if snap.DiskAvailable == 0 && snap.DiskPercent == 100 {
		t.Fatalf("sampleDisk(\"/\") appears to have sampled read-only root: %+v", snap)
	}
}
