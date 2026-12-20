// Package trash moves files to the system Trash, so sidestep never deletes anything outright.
package trash

var mover = move

// Move moves every path to the Trash in a single call. Missing paths are an error.
func Move(paths ...string) error {
	if len(paths) == 0 {
		return nil
	}
	return mover(paths)
}

// Replace routes Move to fn until restore is called. Tests use it so they never fill the user's
// Trash.
func Replace(fn func(paths []string) error) (restore func()) {
	previous := mover
	mover = fn
	return func() { mover = previous }
}
