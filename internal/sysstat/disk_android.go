//go:build android

package sysstat

import "os"

// sampleDisk resolves "/" to the user's home directory on Android: the root
// filesystem is a read-only system partition that always reports 100% full,
// while user storage lives under /data.
func sampleDisk(snap *Snapshot, diskPath string) {
	if diskPath == "" || diskPath == "/" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			diskPath = home
		}
	}
	sampleDiskFallback(snap, diskPath)
}
