package omnibus

import "testing"

func TestCoverHashMatchesImageHashShapeAndDistance(t *testing.T) {
	distance, err := CoverHashDistance("0000000000000000", "0000000000000001")
	if err != nil || distance != 1 {
		t.Fatalf("unexpected ImageHash hamming distance: %d %v", distance, err)
	}
	if _, err := NormalizeCoverHash("native-dhash"); err == nil {
		t.Fatal("accepted a non-ImageHash descriptor")
	}
}

func TestOfflineReferencesExcludeTargetAndUnverifiedItems(t *testing.T) {
	references := []CoverHashReference{
		{CanonicalIssueID: "issue-1", SourceBookID: "target", CoverHash: "0000000000000000", Algorithm: MetronCoverHashAlgorithm, Source: "local", Verified: true},
		{CanonicalIssueID: "issue-2", SourceBookID: "other", CoverHash: "0000000000000001", Algorithm: MetronCoverHashAlgorithm, Source: "local", Verified: false},
		{CanonicalIssueID: "issue-3", SourceBookID: "other", CoverHash: "0000000000000002", Algorithm: MetronCoverHashAlgorithm, Source: "local", Verified: true},
	}
	filtered := FilterOfflineReferences(references, "target", "")
	if len(filtered) != 1 || filtered[0].CanonicalIssueID != "issue-3" {
		t.Fatalf("unsafe offline reference set: %+v", filtered)
	}
	index := NewOfflineCoverHashIndex(2)
	if !index.Add(filtered[0]) || index.Add(filtered[0]) || index.Len() != 1 {
		t.Fatalf("reference index did not deduplicate: len=%d", index.Len())
	}
	if matches := index.Near("0000000000000003", 1); len(matches) != 1 || matches[0].CanonicalIssueID != "issue-3" {
		t.Fatalf("near-hash lookup failed: %+v", matches)
	}
}

func TestLocalCoverReferencesRequireIndependentFingerprint(t *testing.T) {
	references := []LocalCoverReference{
		{CanonicalIssueID: "issue-1", SourceBookID: "target", Source: "local", Verified: true, Fingerprint: ReferenceCoverFingerprint{VisualFingerprints: []uint64{1}}},
		{CanonicalIssueID: "issue-2", SourceBookID: "other", Source: "local", Verified: true},
		{CanonicalIssueID: "issue-3", SourceBookID: "other", Source: "local", Verified: true, Fingerprint: ReferenceCoverFingerprint{VisualFingerprints: []uint64{2}}},
	}
	filtered := FilterLocalCoverReferences(references, "target", "")
	if len(filtered) != 1 || filtered[0].CanonicalIssueID != "issue-3" {
		t.Fatalf("local reference filter was unsafe: %+v", filtered)
	}
}
