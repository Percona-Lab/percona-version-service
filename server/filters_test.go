package server

import (
	"testing"

	"github.com/Masterminds/semver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbVersion "github.com/Percona-Lab/percona-version-service/versionpb/api"
)

func TestPMMFilter(t *testing.T) {
	tests := map[string]struct {
		versions map[string]*pbVersion.Version
		expected map[string]*pbVersion.Version
	}{
		"no versions": {
			versions: map[string]*pbVersion.Version{},
			expected: map[string]*pbVersion.Version{},
		},
		"single PMM2 version": {
			versions: map[string]*pbVersion.Version{
				"2.44.1-1": nil,
			},
			expected: map[string]*pbVersion.Version{
				"2.44.1-1": nil,
			},
		},
		"multiple PMM2 versions": {
			versions: map[string]*pbVersion.Version{
				"2.43.0":   nil,
				"2.44.0":   nil,
				"2.44.1-1": nil,
			},
			expected: map[string]*pbVersion.Version{
				"2.44.1-1": nil,
			},
		},
		"single PMM3 version": {
			versions: map[string]*pbVersion.Version{
				"3.3.1": nil,
			},
			expected: map[string]*pbVersion.Version{
				"3.3.1": nil,
			},
		},
		"multiple PMM3 versions": {
			versions: map[string]*pbVersion.Version{
				"3.2.0": nil,
				"3.3.0": nil,
				"3.3.1": nil,
			},
			expected: map[string]*pbVersion.Version{
				"3.3.1": nil,
			},
		},
		"one PMM2 and one PMM3 version": {
			versions: map[string]*pbVersion.Version{
				"2.44.1-1": nil,
				"3.3.1":    nil,
			},
			expected: map[string]*pbVersion.Version{
				"2.44.1-1": nil,
				"3.3.1":    nil,
			},
		},
		"multiple PMM2 and PMM3 versions": {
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

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := pmmFilter(tt.versions, true)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, tt.versions)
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

	tests := map[string]struct {
		versions map[string]*pbVersion.Version
		apply    string
		current  string
		expected string
		wantCode codes.Code
	}{
		"recommended picks latest recommended branch": {
			versions: matrix(), apply: "recommended", expected: "8.0.45-36.1",
		},
		"latest picks newest branch": {
			versions: matrix(), apply: "latest", expected: "8.4.8-8.1",
		},
		"latest stays on same major.minor": {
			versions: matrix(), apply: "latest", current: "8.0", expected: "8.0.45-36.1",
		},
		"recommended stays on same major.minor": {
			versions: matrix(), apply: "recommended", current: "5.7", expected: "5.7.44-31.65",
		},
		"latest upgrades when current prerelease is higher than latest": {
			versions: matrix(), apply: "latest", current: "5.7.31-99-99", expected: "5.7.44-31.65",
		},
		"exact match resolves recommended version": {
			versions: matrix(), apply: "8.0.45-36.1", expected: "8.0.45-36.1",
		},
		"exact match resolves available version without suffix": {
			versions: matrix(), apply: "8.4.7", expected: "8.4.7-7.1",
		},
		"skips disabled versions": {
			versions: map[string]*pbVersion.Version{
				"8.0.46-37.1": {Status: pbVersion.Status_disabled},
				"8.0.45-36.1": {Status: pbVersion.Status_available},
			},
			apply: "latest", current: "8.0", expected: "8.0.45-36.1",
		},
		"empty matrix returns internal error": {
			versions: map[string]*pbVersion.Version{}, apply: "latest", wantCode: codes.Internal,
		},
		"invalid current returns invalid argument": {
			versions: matrix(), apply: "latest", current: "not-a-version", wantCode: codes.InvalidArgument,
		},
		"unknown exact version returns not found": {
			versions: matrix(), apply: "8.0.99", wantCode: codes.NotFound,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := pxcFilter(tt.versions, tt.apply, tt.current)
			if tt.wantCode != codes.OK {
				assert.Equal(t, tt.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Len(t, tt.versions, 1)
			assert.Contains(t, tt.versions, tt.expected)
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

	tests := map[string]struct {
		versions map[string]*pbVersion.Version
		apply    string
		current  string
		expected string
		wantCode codes.Code
	}{
		"recommended picks latest recommended branch": {
			versions: matrix(), apply: "recommended", expected: "8.0.38-16",
		},
		"latest picks newest branch": {
			versions: matrix(), apply: "latest", expected: "8.3.17-5",
		},
		"latest stays on same major.minor": {
			versions: matrix(), apply: "latest", current: "7.0", expected: "7.0.48-25",
		},
		"recommended stays on same major.minor": {
			versions: matrix(), apply: "recommended", current: "8.0", expected: "8.0.38-16",
		},
		"does not downgrade when current is already latest": {
			versions: matrix(), apply: "latest", current: "8.0.38-16", expected: "8.0.38-16",
		},
		"exact match resolves recommended version": {
			versions: matrix(), apply: "8.0.38-16", expected: "8.0.38-16",
		},
		"exact match resolves available version without suffix": {
			versions: matrix(), apply: "8.0.32", expected: "8.0.32-14",
		},
		"skips disabled versions": {
			versions: map[string]*pbVersion.Version{
				"8.0.39-17": {Status: pbVersion.Status_disabled},
				"8.0.38-16": {Status: pbVersion.Status_available},
			},
			apply: "latest", current: "8.0", expected: "8.0.38-16",
		},
		"empty matrix returns internal error": {
			versions: map[string]*pbVersion.Version{}, apply: "latest", wantCode: codes.Internal,
		},
		"invalid current returns invalid argument": {
			versions: matrix(), apply: "latest", current: "invalid", wantCode: codes.InvalidArgument,
		},
		"unknown exact version returns not found": {
			versions: matrix(), apply: "8.0.99-1", wantCode: codes.NotFound,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := psmdbFilter(tt.versions, tt.apply, tt.current)
			if tt.wantCode != codes.OK {
				assert.Equal(t, tt.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Len(t, tt.versions, 1)
			assert.Contains(t, tt.versions, tt.expected)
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

	tests := map[string]struct {
		versions map[string]*pbVersion.Version
		apply    string
		current  string
		expected string
		wantCode codes.Code
	}{
		"recommended stays on the latest recommended branch": {
			versions: matrix(), apply: "recommended", current: "", expected: "8.4.10-10",
		},
		"latest picks the newest branch": {
			versions: matrix(), apply: "latest", current: "", expected: "9.7.1-1",
		},
		"8.0-recommended": {
			versions: matrix(), apply: "recommended", current: "8.0", expected: "8.0.46-37",
		},
		"8.4-recommended": {
			versions: matrix(), apply: "recommended", current: "8.4", expected: "8.4.10-10",
		},
		"9.7-recommended falls back to the newest 9.7": {
			versions: matrix(), apply: "recommended", current: "9.7", expected: "9.7.1-1",
		},
		"9.7-latest": {
			versions: matrix(), apply: "latest", current: "9.7", expected: "9.7.1-1",
		},
		"branch without a recommended version resolves to its newest": {
			versions: map[string]*pbVersion.Version{
				"9.7.2-2":   {Status: pbVersion.Status_available},
				"9.7.1-1":   {Status: pbVersion.Status_available},
				"8.4.10-10": {Status: pbVersion.Status_recommended},
			},
			apply: "recommended", current: "9.7", expected: "9.7.2-2",
		},
		"disabled versions are skipped in the fallback": {
			versions: map[string]*pbVersion.Version{
				"9.7.2-2":   {Status: pbVersion.Status_disabled},
				"9.7.1-1":   {Status: pbVersion.Status_available},
				"8.4.10-10": {Status: pbVersion.Status_recommended},
			},
			apply: "recommended", current: "9.7", expected: "9.7.1-1",
		},
		"exact match resolves recommended version": {
			versions: matrix(), apply: "8.4.10", expected: "8.4.10-10",
		},
		"exact match resolves available version": {
			versions: matrix(), apply: "8.4.8", expected: "8.4.8-8",
		},
		"empty matrix returns internal error": {
			versions: map[string]*pbVersion.Version{}, apply: "latest", wantCode: codes.Internal,
		},
		"invalid current returns invalid argument": {
			versions: matrix(), apply: "latest", current: "invalid", wantCode: codes.InvalidArgument,
		},
		"unknown exact version returns not found": {
			versions: matrix(), apply: "8.4.99", wantCode: codes.NotFound,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := psFilter(tt.versions, tt.apply, tt.current)
			if tt.wantCode != codes.OK {
				assert.Equal(t, tt.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Len(t, tt.versions, 1)
			_, ok := tt.versions[tt.expected]
			assert.True(t, ok, "expected %s, got %v", tt.expected, keysOf(tt.versions))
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

	tests := map[string]struct {
		versions map[string]*pbVersion.Version
		apply    string
		current  string
		expected string
		wantCode codes.Code
	}{
		"recommended stays on the latest recommended major": {
			versions: matrix(), apply: "recommended", current: "", expected: "18.7.1-2",
		},
		"latest picks the newest major": {
			versions: matrix(), apply: "latest", current: "", expected: "19.0.1-2",
		},
		"18 recommended": {
			versions: matrix(), apply: "recommended", current: "18.6.1-3", expected: "18.7.1-2",
		},
		"rebuild suffix upgrades unsuffixed image": {
			versions: matrix(), apply: "latest", current: "18.7.1", expected: "18.7.1-2",
		},
		"17 recommended": {
			versions: matrix(), apply: "recommended", current: "17", expected: "17.12.1-2",
		},
		"strips Percona Distribution suffix from current": {
			versions: matrix(), apply: "latest", current: "15.7 - Percona Distribution", expected: "15.7",
		},
		"19 recommended falls back to the newest 19": {
			versions: matrix(), apply: "recommended", current: "19.0", expected: "19.0.1-2",
		},
		"19 latest": {
			versions: matrix(), apply: "latest", current: "19.0", expected: "19.0.1-2",
		},
		"disabled images are skipped in the fallback": {
			versions: map[string]*pbVersion.Version{
				"19.0.2-1": {Status: pbVersion.Status_disabled},
				"19.0.1-2": {Status: pbVersion.Status_available},
				"18.7.1-2": {Status: pbVersion.Status_recommended},
			},
			apply: "recommended", current: "19.0", expected: "19.0.1-2",
		},
		"exact match distinguishes unsuffixed and rebuild versions": {
			versions: matrix(), apply: "18.7.1", expected: "18.7.1",
		},
		"exact match resolves rebuild version": {
			versions: matrix(), apply: "18.7.1-2", expected: "18.7.1-2",
		},
		"empty matrix returns internal error": {
			versions: map[string]*pbVersion.Version{}, apply: "latest", wantCode: codes.Internal,
		},
		"invalid current returns invalid argument": {
			versions: matrix(), apply: "latest", current: "invalid", wantCode: codes.InvalidArgument,
		},
		"unknown exact version returns not found": {
			versions: matrix(), apply: "20.1", wantCode: codes.NotFound,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := pgFilter(tt.versions, tt.apply, tt.current)
			if tt.wantCode != codes.OK {
				assert.Equal(t, tt.wantCode, status.Code(err))
				return
			}
			require.NoError(t, err)
			require.Len(t, tt.versions, 1)
			_, ok := tt.versions[tt.expected]
			assert.True(t, ok, "expected %s, got %v", tt.expected, keysOf(tt.versions))
		})
	}
}

func TestDeleteOtherBut(t *testing.T) {
	t.Run("ignores suffix when major.minor.patch is unique", func(t *testing.T) {
		m := map[string]*pbVersion.Version{
			"8.4.11-11": {},
			"8.4.10-10": {},
		}
		require.NoError(t, deleteOtherBut("8.4.11", m))
		assert.Equal(t, []string{"8.4.11-11"}, keysOf(m))
	})

	t.Run("requires exact key when major.minor.patch collides", func(t *testing.T) {
		m := map[string]*pbVersion.Version{
			"18.6.1":   {},
			"18.6.1-3": {},
		}
		require.NoError(t, deleteOtherBut("18.6.1", m))
		assert.Equal(t, []string{"18.6.1"}, keysOf(m))
	})

	t.Run("invalid semver returns internal error", func(t *testing.T) {
		err := deleteOtherBut("not-semver", map[string]*pbVersion.Version{"8.4.11-11": {}})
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
		t.Run(tc.productVersion, func(t *testing.T) {
			got, err := depFilter(deps, tc.productVersion)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}

	got, err := depFilter(nil, "8.4.11-11")
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestTransformRequest(t *testing.T) {
	tests := []struct {
		name     string
		apply    string
		wantApp  string
		wantDB   string
		wantCode codes.Code
	}{
		{name: "branch recommended", apply: "8.4-recommended", wantApp: "recommended", wantDB: "8.4"},
		{name: "branch latest", apply: "9.7-latest", wantApp: "latest", wantDB: "9.7"},
		{name: "major latest", apply: "18-latest", wantApp: "latest", wantDB: "18"},
		{name: "bare recommended", apply: "recommended", wantApp: "recommended", wantDB: ""},
		{name: "exact version", apply: "8.4.11-11", wantApp: "8.4.11-11", wantDB: ""},
		{name: "too many dashes", apply: "8-4-recommended", wantCode: codes.InvalidArgument},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := &pbVersion.ApplyRequest{Apply: tc.apply}
			err := transformRequest(req)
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

	assert.True(t, pgImageNewer(must("17.11.1-3"), must("17.11.1")))
	assert.False(t, pgImageNewer(must("17.11.1"), must("17.11.1-3")))
	assert.True(t, pgImageNewer(must("17.11.1-10"), must("17.11.1-9")))
	assert.False(t, pgImageNewer(must("17.11.1-9"), must("17.11.1-10")))
	assert.True(t, pgImageNewer(must("18.0.0"), must("17.11.1-10")))
	assert.False(t, pgImageNewer(must("17.11.1-10"), must("18.0.0")))

	sorted, err := sortedPGImageVersionsDesc([]string{"17.11.1-9", "17.11.1", "17.11.1-10"})
	require.NoError(t, err)
	assert.Equal(t, []string{"17.11.1-10", "17.11.1-9", "17.11.1"}, []string{
		sorted[0].Original(), sorted[1].Original(), sorted[2].Original(),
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
		"18.6.1-3": map[string]interface{}{">=": []interface{}{map[string]interface{}{"var": "productVersion"}, "18.6.1-3"}},
		"18.6.1":   andRange("18.6.1", "18.6.1-3"),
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
		t.Run(c.productVersion, func(t *testing.T) {
			got, err := pgDepFilter(deps, c.productVersion)
			require.NoError(t, err)
			assert.Equal(t, c.want, got)
		})
	}
}
