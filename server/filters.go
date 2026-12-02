package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/Masterminds/semver"
	pbVersion "github.com/Percona-Lab/percona-version-service/versionpb/api"
	"github.com/diegoholiveira/jsonlogic"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	disabled    = "disabled"
	never       = "never"
	recommended = "recommended"
	latest      = "latest"
)

var majorMinorRegexp = regexp.MustCompile(`^(\d+\.)?(\d+)`)

func psmdbFilter(versions map[string]*pbVersion.Version, apply string, current string) error {
	if len(versions) == 0 {
		return status.Error(codes.Internal, "no versions to filter")
	}

	keys := make([]string, 0, len(versions))
	for k, v := range versions {
		if strings.ToLower(apply) == recommended && v.Status != pbVersion.Status_recommended {
			continue
		}

		keys = append(keys, k)
	}

	sorted, err := sortedVersionsDesc(keys, true)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to sort versions: %v", err)
	}

	if (strings.ToLower(apply) == recommended || strings.ToLower(apply) == latest) && current == "" {
		return deleteOtherBut(sorted[0].String(), versions)
	}

	desired := apply //assume version number
	if strings.ToLower(apply) == recommended || strings.ToLower(apply) == latest {
		desired = current

		c, err := semver.NewVersion(current)
		if err != nil {
			return status.Errorf(codes.InvalidArgument, "invalid current version: %s", current)
		}

		for _, s := range sorted {
			if s.Equal(c) || s.LessThan(c) {
				break
			}

			if versions[s.String()].Status != pbVersion.Status_disabled && c.Major() == s.Major() && c.Minor() == s.Minor() {
				desired = s.String()
				break
			}
		}
	}

	err = deleteOtherBut(desired, versions)
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		return status.Errorf(codes.NotFound, "version %s does not exist", desired)
	}

	return nil
}

func pxcFilter(versions map[string]*pbVersion.Version, apply string, current string) error {
	if len(versions) == 0 {
		return status.Error(codes.Internal, "no versions to filter")
	}

	keys := make([]string, 0, len(versions))
	for k, v := range versions {
		if strings.ToLower(apply) == recommended && v.Status != pbVersion.Status_recommended {
			continue
		}

		keys = append(keys, k)
	}

	sorted, err := sortedVersionsDesc(keys, true)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to sort versions: %v", err)
	}

	if (strings.ToLower(apply) == recommended || strings.ToLower(apply) == latest) && current == "" {
		return deleteOtherBut(sorted[0].String(), versions)
	}

	desired := apply //assume version number
	if strings.ToLower(apply) == recommended || strings.ToLower(apply) == latest {
		desired = current

		c, err := semver.NewVersion(current)
		if err != nil {
			return status.Errorf(codes.InvalidArgument, "invalid current version: %s", current)
		}

		for _, s := range sorted {
			if s.Equal(c) || (s.Major() == c.Major() && s.Minor() == c.Minor() && s.Patch() < c.Patch()) {
				break
			}

			if versions[s.String()].Status != pbVersion.Status_disabled &&
				c.Major() == s.Major() && c.Minor() == s.Minor() {
				desired = s.String()
				if strings.ToLower(apply) == latest {
					break
				}
			}
		}
	}

	err = deleteOtherBut(desired, versions)
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		return status.Errorf(codes.NotFound, "version %s does not exist", desired)
	}

	return nil
}

func pgFilter(versions map[string]*pbVersion.Version, apply string, current string) error {
	if len(versions) == 0 {
		return status.Error(codes.Internal, "no versions to filter")
	}

	apply = strings.ToLower(apply)

	keys := make([]string, 0, len(versions))
	for k, v := range versions {
		if apply == recommended && v.Status != pbVersion.Status_recommended {
			continue
		}

		keys = append(keys, k)
	}

	currentVer := majorMinorRegexp.FindString(current)

	// A PostgreSQL major can be offered before any of its images is promoted to
	// recommended, e.g. right after 19 is added next to 18. Asking for
	// recommended on that major must not fail, so fall back to every image of
	// the major and pick its newest one.
	if apply == recommended && currentVer != "" && !hasMajor(keys, currentVer) {
		keys = keys[:0]
		for k := range versions {
			keys = append(keys, k)
		}
	}

	sorted, err := sortedPGImageVersionsDesc(keys)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to sort versions: %v", err)
	}

	if (apply == recommended || apply == latest) && current == "" {
		return deleteOtherBut(sorted[0].Original(), versions)
	}

	desired := apply //assume version number
	if apply == recommended || apply == latest {
		desired = currentVer

		c, err := semver.NewVersion(currentVer)
		if err != nil {
			return status.Errorf(codes.InvalidArgument, "invalid current version: %s", currentVer)
		}

		for _, s := range sorted {
			// A -N image rebuild on the same X.Y.Z is newer than the unsuffixed version.
			if !pgImageNewer(s, c) {
				break
			}

			key := s.Original()
			v, ok := versions[key]
			if !ok {
				// let's try to find version witout Patch if Patch is equal to zero
				str := s.String()
				if strings.HasSuffix(str, ".0") {
					key = strings.TrimSuffix(str, ".0")
					v, ok = versions[key]
					if !ok {
						return status.Errorf(codes.Internal, "failed to filter version %s", str)
					}
				} else {
					return status.Errorf(codes.Internal, "failed to filter version %s", str)
				}
			}

			if v.Status != pbVersion.Status_disabled && c.Major() == s.Major() {
				desired = key
				break
			}
		}
	}

	err = deleteOtherBut(desired, versions)
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		return status.Errorf(codes.NotFound, "version %s does not exist", desired)
	}

	return nil
}

func psFilter(versions map[string]*pbVersion.Version, apply string, current string) error {
	if len(versions) == 0 {
		return status.Error(codes.Internal, "no versions to filter")
	}

	apply = strings.ToLower(apply)

	keys := make([]string, 0, len(versions))
	for k, v := range versions {
		if apply == recommended && v.Status != pbVersion.Status_recommended {
			continue
		}

		keys = append(keys, k)
	}

	// A database release branch can be offered before any of its versions is
	// promoted to recommended, e.g. right after 9.7 is added next to 8.0 and 8.4.
	// Asking for <branch>-recommended must not fail in that case, so fall back to
	// every version of that branch and pick its newest one.
	branchFallback := apply == recommended && current != "" && !hasBranch(keys, current)
	if branchFallback {
		keys = keys[:0]
		for k := range versions {
			keys = append(keys, k)
		}
	}

	sorted, err := sortedVersionsDesc(keys, true)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to sort versions: %v", err)
	}

	if (apply == recommended || apply == latest) && current == "" {
		return deleteOtherBut(sorted[0].String(), versions)
	}

	desired := apply //assume version number
	if apply == recommended || apply == latest {
		desired = current

		c, err := semver.NewVersion(current)
		if err != nil {
			return status.Errorf(codes.InvalidArgument, "invalid current version: %s", current)
		}

		for _, s := range sorted {
			if s.Equal(c) || s.LessThan(c) {
				break
			}

			if versions[s.String()].Status != pbVersion.Status_disabled &&
				c.Major() == s.Major() && c.Minor() == s.Minor() {
				desired = s.String()
				if apply == latest || branchFallback {
					break
				}
			}
		}
	}

	err = deleteOtherBut(desired, versions)
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		return status.Errorf(codes.NotFound, "version %s does not exist", desired)
	}

	return nil
}

// pmmFilter returns the highest versions of each major PMM release (2 and 3)
func pmmFilter(versions map[string]*pbVersion.Version, preVerIsLower bool) error {
	if len(versions) == 0 {
		return nil
	}

	ver2 := make([]string, 0)
	ver3 := make([]string, 0)
	for k := range versions {
		if strings.HasPrefix(k, "2.") {
			ver2 = append(ver2, k)
		}
		if strings.HasPrefix(k, "3.") {
			ver3 = append(ver3, k)
		}
	}

	keep := make([]string, 0)

	if len(ver2) > 0 {
		sortedVer2, err := sortedVersionsDesc(ver2, preVerIsLower)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to sort pmm2 versions: %v", err)
		}
		keep = append(keep, sortedVer2[0].String())
	}

	if len(ver3) > 0 {
		sortedVer3, err := sortedVersionsDesc(ver3, preVerIsLower)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to sort pmm3 versions: %v", err)
		}
		keep = append(keep, sortedVer3[0].String())
	}

	return deleteOtherButThese(keep, versions)
}

func defaultFilter(versions map[string]*pbVersion.Version, apply string, preVerIsLower bool) error {
	if len(versions) == 0 {
		return nil
	}

	keys := make([]string, 0, len(versions))
	for k := range versions {
		keys = append(keys, k)
	}

	sorted, err := sortedVersionsDesc(keys, preVerIsLower)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to sort versions: %v", err)
	}

	if apply == "" {
		apply = sorted[0].String()
	}

	return deleteOtherBut(apply, versions)
}

func pgDepFilter(versions map[string]interface{}, productVersion string) (string, error) {
	if len(versions) == 0 {
		return "", nil
	}

	keys := make([]string, 0, len(versions))
	for k := range versions {
		keys = append(keys, k)
	}

	sorted, err := sortedVersionsDesc(keys, true)
	if err != nil {
		return "", status.Errorf(codes.Internal, "failed to sort versions: %v", err)
	}

	desired := sorted[0].Original()
	for _, s := range sorted {
		versStr := s.Original()
		rule, ok := versions[versStr]
		if !ok {
			versStr = s.String()
			if strings.HasSuffix(versStr, ".0") {
				versStr = strings.TrimSuffix(versStr, ".0")
			}
			rule, ok = versions[versStr]
			if !ok {
				return "", status.Errorf(codes.Internal, "failed to find deps logic for version %s", s.Original())
			}
		}
		b, err := json.Marshal(rule)
		if err != nil {
			return "", status.Errorf(codes.Internal, "failed to marshal deps logic: %v", err)
		}

		logic := bytes.NewReader(b)
		data := strings.NewReader(fmt.Sprintf(`{  "productVersion" : "%s" }`, productVersion))

		var result bytes.Buffer
		err = jsonlogic.Apply(logic, data, &result)
		if err != nil {
			return "", status.Errorf(codes.Internal, "failed to apply logic: %v", err)
		}

		if strings.TrimSuffix(result.String(), "\n") == "true" {
			desired = versStr
			break
		}
	}

	return desired, nil
}

func depFilter(versions map[string]interface{}, productVersion string) (string, error) {
	if len(versions) == 0 {
		return "", nil
	}

	keys := make([]string, 0, len(versions))
	for k := range versions {
		keys = append(keys, k)
	}

	sorted, err := sortedVersionsDesc(keys, true)
	if err != nil {
		return "", status.Errorf(codes.Internal, "failed to sort versions: %v", err)
	}

	desired := sorted[0].String()
	for _, s := range sorted {
		b, err := json.Marshal(versions[s.String()])
		if err != nil {
			return "", status.Errorf(codes.Internal, "failed to marshal deps logic: %v", err)
		}
		logic := bytes.NewReader(b)
		data := strings.NewReader(fmt.Sprintf(`{  "productVersion" : "%s" }`, productVersion))

		var result bytes.Buffer
		err = jsonlogic.Apply(logic, data, &result)
		if err != nil {
			return "", status.Errorf(codes.Internal, "failed to apply logic: %v", err)
		}

		if strings.TrimSuffix(result.String(), "\n") == "true" {
			desired = s.String()
			break
		}
	}

	return desired, nil
}

func deleteOtherBut(v string, versions map[string]*pbVersion.Version) error {
	sv, err := semver.NewVersion(v)
	if err != nil {
		return status.Errorf(codes.Internal, "failed to parse version: %s", v)
	}

	for k := range versions {
		sk, err := semver.NewVersion(k)
		if err != nil {
			return status.Errorf(codes.Internal, "failed to parse version: %s", k)
		}

		// ignore prerelease/buildmetadata suffix
		if sk.Major() != sv.Major() || sk.Minor() != sv.Minor() || sk.Patch() != sv.Patch() {
			delete(versions, k)
		}
	}

	// check situation when there are more than 1 version with same major.minor.patch in source file
	// in such case do not ignore prerelease/buildmetadata
	if len(versions) > 1 {
		for k := range versions {
			if k != v {
				delete(versions, k)
			}
		}
	}

	return nil
}

func deleteOtherButThese(keep []string, versions map[string]*pbVersion.Version) error {
	for k := range versions {
		if !slices.Contains(keep, k) {
			delete(versions, k)
		}
	}

	return nil
}

// pgImageNewer reports whether a is a newer PostgreSQL image than b.
// A -N suffix on the same X.Y.Z (for example 17.11.1-3 vs 17.11.1) is a newer
// rebuild used by latest/recommended, not an older semver prerelease.
func pgImageNewer(a, b *semver.Version) bool {
	if a.Major() != b.Major() || a.Minor() != b.Minor() || a.Patch() != b.Patch() {
		return a.GreaterThan(b)
	}
	return pgPrereleaseNewer(a.Prerelease(), b.Prerelease())
}

// pgPrereleaseNewer compares -N rebuild suffixes as integers when both sides
// are numeric so that -10 is newer than -9 (Go string compare would reverse that).
func pgPrereleaseNewer(a, b string) bool {
	ai, aErr := strconv.Atoi(a)
	bi, bErr := strconv.Atoi(b)
	if aErr == nil && bErr == nil {
		return ai > bi
	}
	return a > b
}

func sortedPGImageVersionsDesc(versions []string) ([]*semver.Version, error) {
	v := make([]*semver.Version, 0, len(versions))
	for _, k := range versions {
		sv, err := semver.NewVersion(k)
		if err != nil {
			return nil, err
		}
		v = append(v, sv)
	}
	sort.Slice(v, func(i, j int) bool {
		if pgImageNewer(v[i], v[j]) {
			return true
		}
		if pgImageNewer(v[j], v[i]) {
			return false
		}
		return v[i].Original() > v[j].Original()
	})
	return v, nil
}

// sortedVersionsDesc sorts versions and returns array of *semver.Version.
// Set preVerIsLower to true if you want prerelease versions to be lower than versions without it
func sortedVersionsDesc(versions []string, preVerIsLower bool) ([]*semver.Version, error) {
	v := make([]*semver.Version, 0, len(versions))

	for _, k := range versions {
		sv, err := semver.NewVersion(k)
		if err != nil {
			return nil, err
		}
		v = append(v, sv)
	}

	if preVerIsLower {
		sort.Sort(sort.Reverse(semver.Collection(v)))
		return v, nil
	}
	sort.Slice(v, func(i, j int) bool {
		if v[i].Major() == v[j].Major() && v[i].Minor() == v[j].Minor() && v[i].Patch() == v[i].Patch() {
			return v[i].Prerelease() > v[j].Prerelease()
		}
		return v[i].GreaterThan(v[j])
	})

	return v, nil
}

// hasBranch reports whether any of the given versions belongs to the same
// major.minor release branch as ver.
func hasBranch(versions []string, ver string) bool {
	c, err := semver.NewVersion(ver)
	if err != nil {
		return false
	}

	for _, v := range versions {
		s, err := semver.NewVersion(v)
		if err != nil {
			continue
		}

		if s.Major() == c.Major() && s.Minor() == c.Minor() {
			return true
		}
	}

	return false
}

// hasMajor reports whether any of the given versions has the same major as ver.
func hasMajor(versions []string, ver string) bool {
	c, err := semver.NewVersion(ver)
	if err != nil {
		return false
	}

	for _, v := range versions {
		s, err := semver.NewVersion(v)
		if err != nil {
			continue
		}

		if s.Major() == c.Major() {
			return true
		}
	}

	return false
}
