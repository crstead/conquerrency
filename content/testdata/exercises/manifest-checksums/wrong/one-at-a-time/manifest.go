package manifest

// In order and never over the limit, but only one checksum ever runs.
func Checksums(files []string, workers int, sum func(file string) string) []string {
	var sums []string
	for _, f := range files {
		sums = append(sums, sum(f))
	}
	return sums
}
