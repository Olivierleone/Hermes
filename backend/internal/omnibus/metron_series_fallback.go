package omnibus

// collectionSeriesFallbackMatches identifies a potential artwork
// reference without claiming an externally verified GCD identity.
func collectionSeriesFallbackMatches(
	issue IssueReference,
	ref MetronSeriesReference,
) bool {
	return gcdBridgeEligible(issue) &&
		issue.GCDID != "" &&
		ref.GCDID == "" &&
		issue.StartYear != nil &&
		*issue.StartYear >= 1800 &&
		*issue.StartYear <= 2199 &&
		*issue.StartYear == ref.StartYear &&
		ref.MetronID > 0 &&
		ref.SeriesID > 0 &&
		ref.RunVolume > 0 &&
		(issue.RunVolume == nil || *issue.RunVolume == ref.RunVolume) &&
		gcdBridgeText(issue.Series) != "" &&
		gcdBridgeText(issue.Series) == gcdBridgeText(ref.Series) &&
		numberedReferenceNumber(issue.Number) != "" &&
		numberedReferenceNumber(issue.Number) ==
			numberedReferenceNumber(ref.Number) &&
		ref.Source == "metron"
}
