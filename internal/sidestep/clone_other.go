//go:build !darwin

package sidestep

// io.Copy already uses copy_file_range on Linux, so there is nothing to clone here.
func cloneFile(string, string) bool { return false }
