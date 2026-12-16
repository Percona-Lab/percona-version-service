package server

import (
	"fmt"
	"testing"

	"github.com/Masterminds/semver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbVersion "github.com/Percona-Lab/percona-version-service/versionpb/api"
)

func TestPMMFilter(t *testing.T) {
	tests := []struct {
		when     string
		then     string
		versions map[string]*pbVersion.Version
		expected map[string]*pbVersion.Version
	}{
		{
			when:     "matrix is empty",
			then:     "stays empty",
			versions: map[string]*pbVersion.Version{},
			expected: map[string]*pbVersion.Version{},
		},
		{
			when:     "matrix has a single PMM2 version",
			then:     "keeps that PMM2 version",
			versions: map[string]*pbVersion.Version{"2.44.1-1": nil},
			expected: map[string]*pbVersion.Version{"2.44.1-1": nil},
		},
		{
			when: "matrix has multiple PMM2 versions",
			then: "keeps only the highest PMM2 version",
			versions: map[string]*pbVersion.Version{
				"2.43.0":   nil,
				"2.44.0":   nil,
				"2.44.1-1": nil,
			},
			expected: map[string]*pbVersion.Version{"2.44.1-1": nil},
		},
		{
			when:     "matrix has a single PMM3 version",
			then:     "keeps that PMM3 version",
			versions: map[string]*pbVersion.Version{"3.3.1": nil},
			expected: map[string]*pbVersion.Version{"3.3.1": nil},
		},
		{
			when: "matrix has multiple PMM3 versions",
			then: "keeps only the highest PMM3 version",
			versions: map[string]*pbVersion.Version{
				"3.2.0": nil,
				"3.3.0": nil,
				"3.3.1": nil,
			},
			expected: map[string]*pbVersion.Version{"3.3.1": nil},
		},
		{
			when: "matrix has one PMM2 and one PMM3 version",
			then: "keeps both versions",
			versions: map[string]*pbVersion.Version{
				"2.44.1-1": nil,
				"3.3.1":    nil,
			},
			expected: map[string]*pbVersion.Version{
				"2.44.1-1": nil,
				"3.3.1":    nil,
			},
		},
		{
			when: "matrix has multiple PMM2 and PMM3 versions",
			then: "keeps the highest version of each major",
			versions: map[string]*pbVersion.Version{
				"2.43.0":   nil,
				"2.44.0":   nil,
				"2.44.1-1": nil,
				"3.2.0":    nil,
				"3.3.0":    nil,
				"3.3.1":    nil,
			},
			expected: map[string]*pbVersion.Version{
				"2.44.1-1": nil,
				"3.3.1":    nil,
			},
		},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("when %s, then %s", tc.when, tc.then), func(t *testing.T) {
			// When
			err := pmmFilter(tc.versions, true)

			// Then
			require.NoError(t, err)
			assert.Equal(t, tc.expected, tc.versions)
		})
	}
}

func TestPXCFilter(t *testing.T) {
	matrix := func() map[string]*pbVersion.Version {
		return map[string]*pbVersion.Version{
			"8.4.8-8.1":    {Status: pbVersion.Status_available},
			"8.4.7-7.1":    {Status: pbVersion.Status_available},
			"8.0.45-36.1":  {Status: pbVersion.Status_recommended},
			"8.0.44-35.1":  {Status: pbVersion.Status_available},
			"5.7.44-31.65": {Status: pbVersion.Status_recommended},
			"5.7.42-31.65": {Status: pbVersion.Status_available},
		}
	}

	tests := []struct {
		when     string
		then     string
		versions map[string]*pbVersion.Version
		apply    string
		current  string
		expected string
		wantCode codes.Code
	}{
		{
			when:     "apply is recommended without current",
			then:     "picks latest recommended branch",
			versions: matrix(), apply: "recommended", expected: "8.0.45-36.1",
		},
		{
			when:     "apply is latest without current",
			then:     "picks newest branch",
			versions: matrix(), apply: "latest", expected: "8.4.8-8.1",
		},
		{
			when:     "apply is latest with current 8.0",
			then:     "stays on same major.minor",
			versions: matrix(), apply: "latest", current: "8.0", expected: "8.0.45-36.1",
		},
		{
			when:     "apply is recommended with current 5.7",
			then:     "stays on same major.minor",
			versions: matrix(), apply: "recommended", current: "5.7", expected: "5.7.44-31.65",
		},
		{
			when:     "current prerelease is higher than latest patch",
			then:     "still upgrades to newest patch in same branch",
			versions: matrix(), apply: "latest", current: "5.7.31-99-99", expected: "5.7.44-31.65",
		},
		{
			when:     "apply is exact recommended version",
			then:     "returns that version",
			versions: matrix(), apply: "8.0.45-36.1", expected: "8.0.45-36.1",
		},
		{
			when:     "apply is available version without suffix",
			then:     "resolves matching major.minor.patch",
			versions: matrix(), apply: "8.4.7", expected: "8.4.7-7.1",
		},
		{
			when: "newest version in branch is disabled",
			then: "skips disabled version",
			versions: map[string]*pbVersion.Version{
				"8.0.46-37.1": {Status: pbVersion.Status_disabled},
				"8.0.45-36.1": {Status: pbVersion.Status_available},
			},
			apply: "latest", current: "8.0", expected: "8.0.45-36.1",
		},
		{
			when:     "matrix is empty",
			then:     "returns internal error",
			versions: map[string]*pbVersion.Version{}, apply: "latest", wantCode: codes.Internal,
		},
		{
			when:     "current version is invalid",
			then:     "returns invalid argument",
			versions: matrix(), apply: "latest", current: "not-a-version", wantCode: codes.InvalidArgument,
		},
		{
			when:     "exact version does not exist",
			then:     "returns not found",
			versions: matrix(), apply: "8.0.99", wantCode: codes.NotFound,
		},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("when %s, then %s", tc.when, tc.then), func(t *testing.T) {
			// When
			err := pxcFilter(tc.versions, tc.apply, tc.current)

			// Then
			if tc.wantCode != codes.OK {
				assert.Equal(t, tc.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Len(t, tc.versions, 1)
			assert.Contains(t, tc.versions, tc.expected)
		})
	}
}

func TestPSMDBFilter(t *testing.T) {
	matrix := func() map[string]*pbVersion.Version {
		return map[string]*pbVersion.Version{
			"8.3.17-5":  {Status: pbVersion.Status_available},
			"8.0.38-16": {Status: pbVersion.Status_recommended},
			"8.0.32-14": {Status: pbVersion.Status_available},
			"7.0.48-25": {Status: pbVersion.Status_recommended},
			"7.0.43-23": {Status: pbVersion.Status_available},
		}
	}

	tests := []struct {
		when     string
		then     string
		versions map[string]*pbVersion.Version
		apply    string
		current  string
		expected string
		wantCode codes.Code
	}{
		{
			when:     "apply is recommended without current",
			then:     "picks latest recommended branch",
			versions: matrix(), apply: "recommended", expected: "8.0.38-16",
		},
		{
			when:     "apply is latest without current",
			then:     "picks newest branch",
			versions: matrix(), apply: "latest", expected: "8.3.17-5",
		},
		{
			when:     "apply is latest with current 7.0",
			then:     "stays on same major.minor",
			versions: matrix(), apply: "latest", current: "7.0", expected: "7.0.48-25",
		},
		{
			when:     "apply is recommended with current 8.0",
			then:     "stays on same major.minor",
			versions: matrix(), apply: "recommended", current: "8.0", expected: "8.0.38-16",
		},
		{
			when:     "current is already latest",
			then:     "does not downgrade",
			versions: matrix(), apply: "latest", current: "8.0.38-16", expected: "8.0.38-16",
		},
		{
			when:     "apply is exact recommended version",
			then:     "returns that version",
			versions: matrix(), apply: "8.0.38-16", expected: "8.0.38-16",
		},
		{
			when:     "apply is available version without suffix",
			then:     "resolves matching major.minor.patch",
			versions: matrix(), apply: "8.0.32", expected: "8.0.32-14",
		},
		{
			when: "newest version in branch is disabled",
			then: "skips disabled version",
			versions: map[string]*pbVersion.Version{
				"8.0.39-17": {Status: pbVersion.Status_disabled},
				"8.0.38-16": {Status: pbVersion.Status_available},
			},
			apply: "latest", current: "8.0", expected: "8.0.38-16",
		},
		{
			when:     "matrix is empty",
			then:     "returns internal error",
			versions: map[string]*pbVersion.Version{}, apply: "latest", wantCode: codes.Internal,
		},
		{
			when:     "current version is invalid",
			then:     "returns invalid argument",
			versions: matrix(), apply: "latest", current: "invalid", wantCode: codes.InvalidArgument,
		},
		{
			when:     "exact version does not exist",
			then:     "returns not found",
			versions: matrix(), apply: "8.0.99-1", wantCode: codes.NotFound,
		},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("when %s, then %s", tc.when, tc.then), func(t *testing.T) {
			// When
			err := psmdbFilter(tc.versions, tc.apply, tc.current)

			// Then
			if tc.wantCode != codes.OK {
				assert.Equal(t, tc.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Len(t, tc.versions, 1)
			assert.Contains(t, tc.versions, tc.expected)
		})
	}
}

func TestPSFilter(t *testing.T) {
	matrix := func() map[string]*pbVersion.Version {
		return map[string]*pbVersion.Version{
			"9.7.1-1":   {Status: pbVersion.Status_available},
			"8.4.10-10": {Status: pbVersion.Status_recommended},
			"8.4.8-8":   {Status: pbVersion.Status_available},
			"8.0.46-37": {Status: pbVersion.Status_recommended},
			"8.0.45-36": {Status: pbVersion.Status_available},
		}
	}

	tests := []struct {
		when     string
		then     string
		versions map[string]*pbVersion.Version
		apply    string
		current  string
		expected string
		wantCode codes.Code
	}{
		{
			when:     "apply is recommended without current",
			then:     "stays on latest recommended branch",
			versions: matrix(), apply: "recommended", expected: "8.4.10-10",
		},
		{
			when:     "apply is latest without current",
			then:     "picks newest branch",
			versions: matrix(), apply: "latest", expected: "9.7.1-1",
		},
		{
			when:     "apply is recommended with current 8.0",
			then:     "returns recommended 8.0 version",
			versions: matrix(), apply: "recommended", current: "8.0", expected: "8.0.46-37",
		},
		{
			when:     "apply is recommended with current 8.4",
			then:     "returns recommended 8.4 version",
			versions: matrix(), apply: "recommended", current: "8.4", expected: "8.4.10-10",
		},
		{
			when:     "apply is recommended on available-only branch 9.7",
			then:     "falls back to newest 9.7 version",
			versions: matrix(), apply: "recommended", current: "9.7", expected: "9.7.1-1",
		},
		{
			when:     "apply is latest on branch 9.7",
			then:     "returns newest 9.7 version",
			versions: matrix(), apply: "latest", current: "9.7", expected: "9.7.1-1",
		},
		{
			when: "available-only branch has multiple versions",
			then: "fallback picks newest available version",
			versions: map[string]*pbVersion.Version{
				"9.7.2-2":   {Status: pbVersion.Status_available},
				"9.7.1-1":   {Status: pbVersion.Status_available},
				"8.4.10-10": {Status: pbVersion.Status_recommended},
			},
			apply: "recommended", current: "9.7", expected: "9.7.2-2",
		},
		{
			when: "newest version in fallback branch is disabled",
			then: "skips disabled version",
			versions: map[string]*pbVersion.Version{
				"9.7.2-2":   {Status: pbVersion.Status_disabled},
				"9.7.1-1":   {Status: pbVersion.Status_available},
				"8.4.10-10": {Status: pbVersion.Status_recommended},
			},
			apply: "recommended", current: "9.7", expected: "9.7.1-1",
		},
		{
			when:     "apply is exact recommended version without suffix",
			then:     "resolves matching version",
			versions: matrix(), apply: "8.4.10", expected: "8.4.10-10",
		},
		{
			when:     "apply is exact available version without suffix",
			then:     "resolves matching version",
			versions: matrix(), apply: "8.4.8", expected: "8.4.8-8",
		},
		{
			when:     "matrix is empty",
			then:     "returns internal error",
			versions: map[string]*pbVersion.Version{}, apply: "latest", wantCode: codes.Internal,
		},
		{
			when:     "current version is invalid",
			then:     "returns invalid argument",
			versions: matrix(), apply: "latest", current: "invalid", wantCode: codes.InvalidArgument,
		},
		{
			when:     "exact version does not exist",
			then:     "returns not found",
			versions: matrix(), apply: "8.4.99", wantCode: codes.NotFound,
		},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("when %s, then %s", tc.when, tc.then), func(t *testing.T) {
			// When
			err := psFilter(tc.versions, tc.apply, tc.current)

			// Then
			if tc.wantCode != codes.OK {
				assert.Equal(t, tc.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Len(t, tc.versions, 1)
			_, ok := tc.versions[tc.expected]
			assert.True(t, ok, "expected %s, got %v", tc.expected, keysOf(tc.versions))
		})
	}
}

func TestPGFilter(t *testing.T) {
	matrix := func() map[string]*pbVersion.Version {
		return map[string]*pbVersion.Version{
			"19.0.1-2":  {Status: pbVersion.Status_available},
			"18.7.1-2":  {Status: pbVersion.Status_recommended},
			"18.7.1":    {Status: pbVersion.Status_available},
			"18.6.1-3":  {Status: pbVersion.Status_available},
			"17.12.1-2": {Status: pbVersion.Status_recommended},
			"15.7":      {Status: pbVersion.Status_recommended},
		}
	}

	tests := []struct {
		when     string
		then     string
		versions map[string]*pbVersion.Version
		apply    string
		current  string
		expected string
		wantCode codes.Code
	}{
		{
			when:     "apply is recommended without current",
			then:     "stays on latest recommended major",
			versions: matrix(), apply: "recommended", expected: "18.7.1-2",
		},
		{
			when:     "apply is latest without current",
			then:     "picks newest major",
			versions: matrix(), apply: "latest", expected: "19.0.1-2",
		},
		{
			when:     "apply is recommended on older 18 image",
			then:     "upgrades to recommended 18 image",
			versions: matrix(), apply: "recommended", current: "18.6.1-3", expected: "18.7.1-2",
		},
		{
			when:     "current is unsuffixed image with newer rebuild available",
			then:     "upgrades to rebuild image",
			versions: matrix(), apply: "latest", current: "18.7.1", expected: "18.7.1-2",
		},
		{
			when:     "apply is recommended with major 17",
			then:     "returns recommended 17 image",
			versions: matrix(), apply: "recommended", current: "17", expected: "17.12.1-2",
		},
		{
			when:     "current includes Percona Distribution suffix",
			then:     "strips suffix and resolves version",
			versions: matrix(), apply: "latest", current: "15.7 - Percona Distribution", expected: "15.7",
		},
		{
			when:     "apply is recommended on available-only major 19",
			then:     "falls back to newest 19 image",
			versions: matrix(), apply: "recommended", current: "19.0", expected: "19.0.1-2",
		},
		{
			when:     "apply is latest on major 19",
			then:     "returns newest 19 image",
			versions: matrix(), apply: "latest", current: "19.0", expected: "19.0.1-2",
		},
		{
			when: "newest image in fallback major is disabled",
			then: "skips disabled image",
			versions: map[string]*pbVersion.Version{
				"19.0.2-1": {Status: pbVersion.Status_disabled},
				"19.0.1-2": {Status: pbVersion.Status_available},
				"18.7.1-2": {Status: pbVersion.Status_recommended},
			},
			apply: "recommended", current: "19.0", expected: "19.0.1-2",
		},
		{
			when:     "apply is exact unsuffixed version alongside rebuild",
			then:     "matches unsuffixed version",
			versions: matrix(), apply: "18.7.1", expected: "18.7.1",
		},
		{
			when:     "apply is exact rebuild version",
			then:     "matches rebuild version",
			versions: matrix(), apply: "18.7.1-2", expected: "18.7.1-2",
		},
		{
			when:     "matrix is empty",
			then:     "returns internal error",
			versions: map[string]*pbVersion.Version{}, apply: "latest", wantCode: codes.Internal,
		},
		{
			when:     "current version is invalid",
			then:     "returns invalid argument",
			versions: matrix(), apply: "latest", current: "invalid", wantCode: codes.InvalidArgument,
		},
		{
			when:     "exact version does not exist",
			then:     "returns not found",
			versions: matrix(), apply: "20.1", wantCode: codes.NotFound,
		},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("when %s, then %s", tc.when, tc.then), func(t *testing.T) {
			// When
			err := pgFilter(tc.versions, tc.apply, tc.current)

			// Then
			if tc.wantCode != codes.OK {
				assert.Equal(t, tc.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Len(t, tc.versions, 1)
			_, ok := tc.versions[tc.expected]
			assert.True(t, ok, "expected %s, got %v", tc.expected, keysOf(tc.versions))
		})
	}
}

func TestDeleteOtherBut(t *testing.T) {
	t.Run("when major.minor.patch is unique, then ignores prerelease suffix", func(t *testing.T) {
		// Case
		m := map[string]*pbVersion.Version{
			"8.4.11-11": {},
			"8.4.10-10": {},
		}

		// When
		err := deleteOtherBut("8.4.11", m)

		// Then
		require.NoError(t, err)
		assert.Equal(t, []string{"8.4.11-11"}, keysOf(m))
	})

	t.Run("when major.minor.patch collides, then requires exact key match", func(t *testing.T) {
		// Case
		m := map[string]*pbVersion.Version{
			"18.6.1":   {},
			"18.6.1-3": {},
		}

		// When
		err := deleteOtherBut("18.6.1", m)

		// Then
		require.NoError(t, err)
		assert.Equal(t, []string{"18.6.1"}, keysOf(m))
	})

	t.Run("when version is not semver, then returns internal error", func(t *testing.T) {
		// Case
		m := map[string]*pbVersion.Version{"8.4.11-11": {}}

		// When
		err := deleteOtherBut("not-semver", m)

		// Then
		assert.Equal(t, codes.Internal, status.Code(err))
	})
}

func TestDepFilter(t *testing.T) {
	andRange := func(lo, hi string) map[string]interface{} {
		return map[string]interface{}{
			"and": []interface{}{
				map[string]interface{}{">=": []interface{}{map[string]interface{}{"var": "productVersion"}, lo}},
				map[string]interface{}{"<": []interface{}{map[string]interface{}{"var": "productVersion"}, hi}},
			},
		}
	}

	deps := map[string]interface{}{
		"8.0.35-36.1": andRange("8.0", "8.4"),
		"8.4.0-7.1":   andRange("8.4", "9"),
		"9.7.1-rc1.1": map[string]interface{}{">=": []interface{}{map[string]interface{}{"var": "productVersion"}, "9.7"}},
	}

	for _, tc := range []struct {
		productVersion string
		want           string
	}{
		{"8.0.46-37", "8.0.35-36.1"},
		{"8.4.11-11", "8.4.0-7.1"},
		{"9.7.2-2", "9.7.1-rc1.1"},
	} {
		t.Run(fmt.Sprintf("when productVersion is %s, then selects %s", tc.productVersion, tc.want), func(t *testing.T) {
			// When
			got, err := depFilter(deps, tc.productVersion)

			// Then
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}

	t.Run("when deps map is empty, then returns empty string", func(t *testing.T) {
		// When
		got, err := depFilter(nil, "8.4.11-11")

		// Then
		require.NoError(t, err)
		assert.Empty(t, got)
	})
}

func TestTransformRequest(t *testing.T) {
	tests := []struct {
		when     string
		then     string
		apply    string
		wantApp  string
		wantDB   string
		wantCode codes.Code
	}{
		{when: "apply is 8.4-recommended", then: "splits into recommended and dbVersion 8.4", apply: "8.4-recommended", wantApp: "recommended", wantDB: "8.4"},
		{when: "apply is 9.7-latest", then: "splits into latest and dbVersion 9.7", apply: "9.7-latest", wantApp: "latest", wantDB: "9.7"},
		{when: "apply is 18-latest", then: "splits into latest and dbVersion 18", apply: "18-latest", wantApp: "latest", wantDB: "18"},
		{when: "apply is bare recommended", then: "leaves request unchanged", apply: "recommended", wantApp: "recommended", wantDB: ""},
		{when: "apply is exact version", then: "leaves request unchanged", apply: "8.4.11-11", wantApp: "8.4.11-11", wantDB: ""},
		{when: "apply has multiple dashes with suffix", then: "returns invalid argument", apply: "8-4-recommended", wantCode: codes.InvalidArgument},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("when %s, then %s", tc.when, tc.then), func(t *testing.T) {
			// Case
			req := &pbVersion.ApplyRequest{Apply: tc.apply}

			// When
			err := transformRequest(req)

			// Then
			if tc.wantCode != codes.OK {
				assert.Equal(t, tc.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantApp, req.Apply)
			assert.Equal(t, tc.wantDB, req.DatabaseVersion)
		})
	}
}

func keysOf(m map[string]*pbVersion.Version) []string {
	k := make([]string, 0, len(m))
	for v := range m {
		k = append(k, v)
	}
	return k
}

func TestPgImageNewer(t *testing.T) {
	must := func(s string) *semver.Version {
		t.Helper()
		v, err := semver.NewVersion(s)
		require.NoError(t, err)
		return v
	}

	t.Run("when comparing PG image rebuilds, then treats -N numerically as newer", func(t *testing.T) {
		assert.True(t, pgImageNewer(must("17.11.1-3"), must("17.11.1")))
		assert.False(t, pgImageNewer(must("17.11.1"), must("17.11.1-3")))
		assert.True(t, pgImageNewer(must("17.11.1-10"), must("17.11.1-9")))
		assert.False(t, pgImageNewer(must("17.11.1-9"), must("17.11.1-10")))
		assert.True(t, pgImageNewer(must("18.0.0"), must("17.11.1-10")))
		assert.False(t, pgImageNewer(must("17.11.1-10"), must("18.0.0")))
	})

	t.Run("when sorting PG images descending, then orders rebuilds numerically", func(t *testing.T) {
		// When
		sorted, err := sortedPGImageVersionsDesc([]string{"17.11.1-9", "17.11.1", "17.11.1-10"})

		// Then
		require.NoError(t, err)
		assert.Equal(t, []string{"17.11.1-10", "17.11.1-9", "17.11.1"}, []string{
			sorted[0].Original(), sorted[1].Original(), sorted[2].Original(),
		})
	})
}

func TestPgDepFilterImageRebuildKeys(t *testing.T) {
	andRange := func(lo, hi string) map[string]interface{} {
		return map[string]interface{}{
			"and": []interface{}{
				map[string]interface{}{">=": []interface{}{map[string]interface{}{"var": "productVersion"}, lo}},
				map[string]interface{}{"<": []interface{}{map[string]interface{}{"var": "productVersion"}, hi}},
			},
		}
	}

	deps := map[string]interface{}{
		"18.6.1-3":  map[string]interface{}{">=": []interface{}{map[string]interface{}{"var": "productVersion"}, "18.6.1-3"}},
		"18.6.1":    andRange("18.6.1", "18.6.1-3"),
		"17.11.1-3": andRange("17.11.1-3", "18.0"),
		"17.11.1":   andRange("17.11.1", "17.11.1-3"),
		"16.15-3":   andRange("16.15-3", "17.0"),
		"16.15":     andRange("16.15", "16.15-3"),
		"15.19-3":   andRange("15.19-3", "16.0"),
		"15.19":     andRange("15.19", "15.19-3"),
		"14.24-3":   andRange("14.24-3", "15.0"),
		"14.24":     andRange("14.24", "14.24-3"),
	}

	cases := []struct {
		productVersion string
		want           string
	}{
		{"18.6.1-3", "18.6.1-3"},
		{"18.6.1", "18.6.1"},
		{"17.11.1-3", "17.11.1-3"},
		{"17.11.1", "17.11.1"},
		{"16.15-3", "16.15-3"},
		{"16.15", "16.15"},
		{"15.19-3", "15.19-3"},
		{"15.19", "15.19"},
		{"14.24-3", "14.24-3"},
		{"14.24", "14.24"},
	}

	for _, c := range cases {
		t.Run(fmt.Sprintf("when productVersion is %s, then selects %s", c.productVersion, c.want), func(t *testing.T) {
			// When
			got, err := pgDepFilter(deps, c.productVersion)

			// Then
			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}
