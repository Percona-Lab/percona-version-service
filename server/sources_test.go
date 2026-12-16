package server

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/Masterminds/semver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pbVersion "github.com/Percona-Lab/percona-version-service/versionpb/api"
)

var loadSourcesOnce sync.Once

func mustLoadSources(t *testing.T) {
	t.Helper()
	var loadErr error
	loadSourcesOnce.Do(func() {
		loadErr = loadSources("../sources")
	})
	require.NoError(t, loadErr)
}

type operatorRelease struct {
	product string
	version string
}

func discoverOperatorReleases(t *testing.T) []operatorRelease {
	t.Helper()
	entries, err := os.ReadDir("../sources")
	require.NoError(t, err)

	var releases []operatorRelease
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "operator.") || !strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".dep.json") {
			continue
		}
		trimmed := strings.TrimSuffix(strings.TrimPrefix(name, "operator."), ".json")
		lastDot := strings.LastIndex(trimmed, ".")
		require.Greater(t, lastDot, 0, "unexpected source filename: %s", name)

		releases = append(releases, operatorRelease{
			version: trimmed[:lastDot],
			product: trimmed[lastDot+1:],
		})
	}

	sort.Slice(releases, func(i, j int) bool {
		if releases[i].product != releases[j].product {
			return releases[i].product < releases[j].product
		}
		return releases[i].version < releases[j].version
	})

	require.NotEmpty(t, releases)
	return releases
}

func TestAllSourceFilesOperatorAndDeps(t *testing.T) {
	mustLoadSources(t)
	backend := &Backend{}
	ctx := context.Background()

	for _, rel := range discoverOperatorReleases(t) {
		t.Run(fmt.Sprintf("case %s/%s", rel.product, rel.version), func(t *testing.T) {
			t.Run("when requesting operator matrix and deps, then returns valid metadata and required components", func(t *testing.T) {
				// When
				resp, err := backend.Operator(ctx, &pbVersion.OperatorRequest{
					Product:         rel.product,
					OperatorVersion: rel.version,
				})
				_, depErr := getDep(rel.product, rel.version)

				// Then
				require.NoError(t, err)
				require.NoError(t, depErr, "missing or invalid dep.json")
				require.Len(t, resp.Versions, 1)

				op := resp.Versions[0]
				assert.Equal(t, rel.product, op.Product)
				assert.Equal(t, rel.version, op.Operator)
				require.Len(t, op.Matrix.Operator, 1)
				assert.Contains(t, op.Matrix.Operator, rel.version)

				assertRequiredComponents(t, rel.product, rel.version, op.Matrix)
			})
		})
	}
}

func TestAllSourceFilesApplyInvariants(t *testing.T) {
	mustLoadSources(t)
	backend := &Backend{}
	ctx := context.Background()

	for _, rel := range discoverOperatorReleases(t) {
		t.Run(fmt.Sprintf("case %s/%s", rel.product, rel.version), func(t *testing.T) {
			opResp, err := backend.Operator(ctx, &pbVersion.OperatorRequest{
				Product:         rel.product,
				OperatorVersion: rel.version,
			})
			require.NoError(t, err)
			fullMatrix := opResp.Versions[0].Matrix
			dbMap := dbMatrixFor(rel.product, fullMatrix)
			require.NotEmpty(t, dbMap)

			t.Run("when apply is latest, then returns single filtered matrix", func(t *testing.T) {
				// When
				resp, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
					Product:         rel.product,
					OperatorVersion: rel.version,
					Apply:           "latest",
				})

				// Then
				require.NoError(t, err)
				assertAppliedMatrix(t, rel.product, fullMatrix, resp.Versions[0].Matrix)
			})

			t.Run("when apply is recommended, then returns a recommended db version", func(t *testing.T) {
				// When
				resp, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
					Product:         rel.product,
					OperatorVersion: rel.version,
					Apply:           "recommended",
				})

				// Then
				require.NoError(t, err)
				assertAppliedMatrix(t, rel.product, fullMatrix, resp.Versions[0].Matrix)
				recVer := singleKey(t, dbMatrixFor(rel.product, resp.Versions[0].Matrix))
				assert.Equal(t, pbVersion.Status_recommended, dbMap[recVer].Status)
			})

			t.Run("when apply targets each db branch, then stays within branch", func(t *testing.T) {
				for branch, hasRecommended := range dbBranches(t, rel.product, dbMap) {
					if isKnownLegacyDepMismatch(rel, branch) {
						continue
					}

					// When
					latestBySuffix, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
						Product:         rel.product,
						OperatorVersion: rel.version,
						Apply:           branch + "-latest",
					})
					require.NoError(t, err, "apply %s-latest", branch)

					latestByDB, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
						Product:         rel.product,
						OperatorVersion: rel.version,
						Apply:           "latest",
						DatabaseVersion: branch,
					})
					require.NoError(t, err, "apply latest with dbVersion=%s", branch)

					// Then
					assertAppliedMatrix(t, rel.product, fullMatrix, latestBySuffix.Versions[0].Matrix)
					gotSuffix := singleKey(t, dbMatrixFor(rel.product, latestBySuffix.Versions[0].Matrix))
					assert.Equal(t, branch, branchOf(t, rel.product, gotSuffix))
					assert.Equal(t, gotSuffix, singleKey(t, dbMatrixFor(rel.product, latestByDB.Versions[0].Matrix)))

					if hasRecommended || rel.product == "ps-operator" || rel.product == "pg-operator" {
						recBranch, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
							Product:         rel.product,
							OperatorVersion: rel.version,
							Apply:           branch + "-recommended",
						})
						require.NoError(t, err, "apply %s-recommended", branch)
						assertAppliedMatrix(t, rel.product, fullMatrix, recBranch.Versions[0].Matrix)
						gotRec := singleKey(t, dbMatrixFor(rel.product, recBranch.Versions[0].Matrix))
						assert.Equal(t, branch, branchOf(t, rel.product, gotRec))
						if hasRecommended {
							assert.Equal(t, pbVersion.Status_recommended, dbMap[gotRec].Status)
						}
					}
				}
			})

			t.Run("when apply targets each exact db version, then resolves all sidecar deps", func(t *testing.T) {
				for ver := range dbMap {
					if isKnownLegacyDepMismatch(rel, ver) {
						continue
					}

					// When
					exactResp, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
						Product:         rel.product,
						OperatorVersion: rel.version,
						Apply:           ver,
					})

					// Then
					require.NoError(t, err, "exact apply %s", ver)
					assertAppliedMatrix(t, rel.product, fullMatrix, exactResp.Versions[0].Matrix)
					assert.Equal(t, ver, singleKey(t, dbMatrixFor(rel.product, exactResp.Versions[0].Matrix)))
				}
			})
		})
	}
}

func TestBackendApplySpecialCases(t *testing.T) {
	mustLoadSources(t)
	backend := &Backend{}
	ctx := context.Background()

	t.Run("when apply is disabled or never, then returns empty response", func(t *testing.T) {
		for _, apply := range []string{"disabled", "never"} {
			// When
			resp, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
				Product:         "ps-operator",
				OperatorVersion: "1.3.0",
				Apply:           apply,
			})

			// Then
			require.NoError(t, err)
			assert.Empty(t, resp.Versions)
		}
	})

	t.Run("when product is pmm-server, then apply returns unimplemented", func(t *testing.T) {
		// When
		_, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
			Product:         "pmm-server",
			OperatorVersion: "2.19.0",
			Apply:           "latest",
		})

		// Then
		assert.Equal(t, codes.Unimplemented, status.Code(err))
	})

	t.Run("when product is unknown, then apply returns not found", func(t *testing.T) {
		// When
		_, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
			Product:         "unknown-operator",
			OperatorVersion: "1.0.0",
			Apply:           "latest",
		})

		// Then
		assert.Equal(t, codes.NotFound, status.Code(err))
	})

	t.Run("when requesting pmm-server operator version, then returns operator matrix", func(t *testing.T) {
		// When
		resp, err := backend.Operator(ctx, &pbVersion.OperatorRequest{
			Product:         "pmm-server",
			OperatorVersion: "2.19.0",
		})

		// Then
		require.NoError(t, err)
		require.Len(t, resp.Versions, 1)
		assert.Len(t, resp.Versions[0].Matrix.PxcOperator, 1)
		assert.Len(t, resp.Versions[0].Matrix.PsmdbOperator, 1)
	})

	t.Run("when operator version does not exist, then operator returns not found", func(t *testing.T) {
		// When
		_, err := backend.Operator(ctx, &pbVersion.OperatorRequest{
			Product:         "ps-operator",
			OperatorVersion: "99.99.99",
		})

		// Then
		assert.Equal(t, codes.NotFound, status.Code(err))
	})

	t.Run("when apply option format is invalid, then returns invalid argument", func(t *testing.T) {
		// When
		_, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
			Product:         "ps-operator",
			OperatorVersion: "1.3.0",
			Apply:           "8-4-recommended",
		})

		// Then
		assert.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	t.Run("when exact db version does not exist, then apply propagates not found for each product", func(t *testing.T) {
		for _, tc := range []struct {
			product string
			version string
		}{
			{"pxc-operator", "1.20.0"},
			{"psmdb-operator", "1.24.0"},
			{"pg-operator", "3.1.1"},
			{"ps-operator", "1.3.0"},
		} {
			t.Run(tc.product, func(t *testing.T) {
				// When
				_, err := backend.Apply(ctx, &pbVersion.ApplyRequest{
					Product:         tc.product,
					OperatorVersion: tc.version,
					Apply:           "99.99.99",
				})

				// Then
				assert.Equal(t, codes.NotFound, status.Code(err))
			})
		}
	})

	t.Run("when listing product releases, then returns all matching versions", func(t *testing.T) {
		for _, product := range []string{"pxc-operator", "psmdb-operator", "pg-operator", "ps-operator", "pmm-server"} {
			// When
			resp, err := backend.Product(ctx, &pbVersion.ProductRequest{Product: product})

			// Then
			require.NoError(t, err)
			require.NotEmpty(t, resp.Versions)
			for _, v := range resp.Versions {
				assert.Equal(t, product, v.Product)
			}
		}
	})
}

// Historical source file operator.2.1.0.pg-operator.dep.json references "14.6"
// instead of "14.7" present in operator.2.1.0.pg-operator.json.
func isKnownLegacyDepMismatch(rel operatorRelease, verOrBranch string) bool {
	return rel.product == "pg-operator" && rel.version == "2.1.0" && (verOrBranch == "14" || verOrBranch == "14.7")
}

func dbMatrixFor(product string, m *pbVersion.VersionMatrix) map[string]*pbVersion.Version {
	switch product {
	case "pxc-operator":
		return m.Pxc
	case "psmdb-operator":
		return m.Mongod
	case "pg-operator":
		return m.Postgresql
	case "ps-operator":
		return m.Mysql
	default:
		return nil
	}
}

func branchOf(t *testing.T, product, ver string) string {
	t.Helper()
	sv, err := semver.NewVersion(ver)
	require.NoError(t, err, "invalid version %s", ver)
	if product == "pg-operator" {
		return fmt.Sprintf("%d", sv.Major())
	}
	return fmt.Sprintf("%d.%d", sv.Major(), sv.Minor())
}

func dbBranches(t *testing.T, product string, dbMap map[string]*pbVersion.Version) map[string]bool {
	t.Helper()
	branches := make(map[string]bool)
	for ver, meta := range dbMap {
		b := branchOf(t, product, ver)
		if meta.Status == pbVersion.Status_recommended {
			branches[b] = true
		} else if _, exists := branches[b]; !exists {
			branches[b] = false
		}
	}
	return branches
}

func singleKey(t *testing.T, m map[string]*pbVersion.Version) string {
	t.Helper()
	require.Len(t, m, 1)
	for k := range m {
		return k
	}
	return ""
}

func assertRequiredComponents(t *testing.T, product, ver string, m *pbVersion.VersionMatrix) {
	t.Helper()
	sv, err := semver.NewVersion(ver)
	require.NoError(t, err)

	switch product {
	case "pxc-operator":
		assert.NotEmpty(t, m.Pxc)
		assert.NotEmpty(t, m.Pmm)
		assert.NotEmpty(t, m.Proxysql)
		assert.NotEmpty(t, m.Backup)
		if ver == "1.4.0" {
			assert.Empty(t, m.Haproxy)
		} else {
			assert.NotEmpty(t, m.Haproxy)
		}
	case "psmdb-operator":
		assert.NotEmpty(t, m.Mongod)
		assert.NotEmpty(t, m.Pmm)
		assert.NotEmpty(t, m.Backup)
	case "pg-operator":
		assert.NotEmpty(t, m.Postgresql)
		assert.NotEmpty(t, m.Pmm)
		assert.NotEmpty(t, m.Pgbackrest)
		assert.NotEmpty(t, m.Pgbouncer)
		if sv.Major() == 1 {
			assert.NotEmpty(t, m.PgbackrestRepo)
			assert.NotEmpty(t, m.Pgbadger)
		}
		if sv.Major() >= 3 {
			assert.NotEmpty(t, m.Pgupgrade)
			if sv.Minor() >= 1 || sv.Major() > 3 {
				assert.NotEmpty(t, m.LogCollector)
			} else {
				assert.Empty(t, m.LogCollector)
			}
		}
	case "ps-operator":
		assert.NotEmpty(t, m.Mysql)
		assert.NotEmpty(t, m.Pmm)
		assert.NotEmpty(t, m.Backup)
		assert.NotEmpty(t, m.Orchestrator)
		assert.NotEmpty(t, m.Router)
		if sv.Major() > 1 || (sv.Major() == 1 && sv.Minor() >= 3) {
			assert.NotEmpty(t, m.LogCollector)
		} else {
			assert.Empty(t, m.LogCollector)
		}
	}
}

func assertAppliedMatrix(t *testing.T, product string, full, applied *pbVersion.VersionMatrix) {
	t.Helper()
	assert.Len(t, dbMatrixFor(product, applied), 1)
	assert.Len(t, applied.Operator, 1)

	checkComponent := func(name string, src, dst map[string]*pbVersion.Version) {
		if len(src) == 0 {
			return
		}
		require.Len(t, dst, 1, "%s should filter to 1 version", name)
		for k := range dst {
			assert.Contains(t, src, k, "%s returned unknown version %s", name, k)
		}
	}

	if len(full.Pmm) > 0 {
		assert.GreaterOrEqual(t, len(applied.Pmm), 1, "pmm should have at least 1 version")
		assert.LessOrEqual(t, len(applied.Pmm), 2, "pmm should have at most 2 versions (pmm2 + pmm3)")
		for k := range applied.Pmm {
			assert.Contains(t, full.Pmm, k)
		}
	}

	checkComponent("backup", full.Backup, applied.Backup)
	checkComponent("proxysql", full.Proxysql, applied.Proxysql)
	checkComponent("haproxy", full.Haproxy, applied.Haproxy)
	checkComponent("orchestrator", full.Orchestrator, applied.Orchestrator)
	checkComponent("router", full.Router, applied.Router)
	checkComponent("toolkit", full.Toolkit, applied.Toolkit)
	checkComponent("binlog_server", full.BinlogServer, applied.BinlogServer)
	checkComponent("log_collector", full.LogCollector, applied.LogCollector)
	checkComponent("pgbackrest", full.Pgbackrest, applied.Pgbackrest)
	checkComponent("pgbackrest_repo", full.PgbackrestRepo, applied.PgbackrestRepo)
	checkComponent("pgbadger", full.Pgbadger, applied.Pgbadger)
	checkComponent("pgbouncer", full.Pgbouncer, applied.Pgbouncer)
	checkComponent("pgupgrade", full.Pgupgrade, applied.Pgupgrade)
	checkComponent("postgis", full.Postgis, applied.Postgis)
}
