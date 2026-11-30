package bulk

// The iterations a race of `candidates` candidates showing `shown` rows is expected to run, every lane together: the
// first result floor's worth with only the ceiling dropping, then the shown rows and the baseline to
// BulkRaceShownIterations. The run card gates on it and the progress bar starts from it; the browser has the same
// integer formula.
func estimateBulkSimIterations(candidates int, shown int) int64 {
	c := int64(candidates)
	var iterations int64
	for n := int64(0); n < BulkRaceResultFloor; n += BulkRaceBlockIterations {
		iterations += (min(c, bulkRaceCeiling(c, shown, n)) + 1) * BulkRaceBlockIterations
	}
	return iterations + int64(shown+1)*(BulkRaceShownIterations-BulkRaceResultFloor)
}
