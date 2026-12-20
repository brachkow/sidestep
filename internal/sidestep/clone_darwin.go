package sidestep

import "golang.org/x/sys/unix"

// On APFS a clone shares blocks with the source until either side changes, so it costs no time
// or space up front. It fails across volumes or on other file systems, and the caller then copies
// the bytes.
func cloneFile(source, destination string) bool {
	return unix.Clonefile(source, destination, unix.CLONE_NOFOLLOW) == nil
}
