//go:build !darwin

package trash

import "github.com/Bios-Marcel/wastebasket/v2"

// wastebasket follows the FreeDesktop.org trash spec on Linux and BSD.
func move(paths []string) error {
	return wastebasket.Trash(paths...)
}
