package strm

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// isMountedDirectory reports whether path itself is a mount point in the current
// Linux mount namespace. Checking only os.Stat is insufficient because the image
// may contain an ordinary directory at the same path.
func isMountedDirectory(path string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	file, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return false
	}
	defer file.Close()
	return mountInfoContains(file, filepath.Clean(abs))
}

func mountInfoContains(reader io.Reader, target string) bool {
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		// mountinfo fields before the " - " separator include mountpoint at index 4.
		if len(fields) < 6 {
			continue
		}
		mountPoint := filepath.Clean(unescapeMountInfoPath(fields[4]))
		if mountPoint == target {
			return true
		}
	}
	return false
}

func unescapeMountInfoPath(path string) string {
	return strings.NewReplacer(
		"\\040", " ",
		"\\011", "\t",
		"\\012", "\n",
		"\\134", "\\",
	).Replace(path)
}
