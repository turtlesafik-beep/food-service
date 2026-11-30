package backup

import (
	"fmt"
	"syscall"
)

// ensureFreeSpace refuses an operation before it can fill the disk. The project
// runs on Linux in the production container, where Statfs is available without
// an extra dependency.
func ensureFreeSpace(directory string, need int64) error {
	if need <= 0 {
		return nil
	}
	var stat syscall.Statfs_t
	if err := syscall.Statfs(directory, &stat); err != nil {
		return fmt.Errorf("read free disk space for %s: %w", directory, err)
	}
	available := int64(stat.Bavail) * int64(stat.Bsize)
	if available < need {
		return fmt.Errorf(
			"%w: требуется %d МБ, доступно %d МБ в %s",
			ErrNoDiskSpace,
			need>>20,
			available>>20,
			directory,
		)
	}
	return nil
}
