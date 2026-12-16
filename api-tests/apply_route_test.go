package api_tests

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/Masterminds/semver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Percona-Lab/percona-version-service/client"
	"github.com/Percona-Lab/percona-version-service/client/models"
	"github.com/Percona-Lab/percona-version-service/client/version_service"
)

func TestApplyAllLoadedOperatorVersions(t *testing.T) {
	c := cli()

	for _, product := range operatorProducts {
		versions := listOperatorVersions(t, c, product)

		for _, op := range versions {
			t.Run(fmt.Sprintf("case %s/%s", product, op.Operator), func(t *testing.T) {
				for _, apply := range []string{"latest", "recommended"} {
					t.Run(fmt.Sprintf("when apply is %s, then returns single filtered matrix", apply), func(t *testing.T) {
						// When
						resp := mustApply(t, c, product, op.Operator, apply, "")

						// Then
						assertSingleFilteredMatrix(t, product, op.Matrix, resp.Matrix)
					})
				}
			})
		}

		newest := versions[len(versions)-1]
		t.Run(fmt.Sprintf("case %s/%s newest release", product, newest.Operator), func(t *testing.T) {
			t.Run("when apply targets each db branch, then stays within branch", func(t *testing.T) {
				branches := matrixBranches(t, product, dbVersions(product, newest.Matrix))
				for branch, hasRecommended := range branches {
					// When
					bySuffix := mustApply(t, c, product, newest.Operator, branch+"-latest", "")
					byDBVer := mustApply(t, c, product, newest.Operator, "latest", branch)

					// Then
					assertSingleFilteredMatrix(t, product, newest.Matrix, bySuffix.Matrix)
					got := getVersion(dbVersions(product, bySuffix.Matrix))
					assert.Equal(t, branch, branchKey(t, product, got))
					assert.Equal(t, got, getVersion(dbVersions(product, byDBVer.Matrix)))

					if hasRecommended || product == "ps-operator" || product == "pg-operator" {
						rec := mustApply(t, c, product, newest.Operator, branch+"-recommended", "")
						assertSingleFilteredMatrix(t, product, newest.Matrix, rec.Matrix)
						assert.Equal(t, branch, branchKey(t, product, getVersion(dbVersions(product, rec.Matrix))))
					}
				}
			})
		})
	}
}

func TestApplySmoke(t *testing.T) {
	c := cli()

	t.Run("case pxc-operator", func(t *testing.T) {
		cases := []struct {
			when      string
			apply     string
			operator  string
			dbVersion string
			wantPXC   string
			wantPMMs  int
		}{
			{"apply is latest", "latest", "1.20.0", "", "8.4.8-8.1", 2},
			{"apply is recommended", "recommended", "1.20.0", "", "8.4.8-8.1", 2},
			{"apply is 8.0-recommended", "8.0-recommended", "1.20.0", "", "8.0.45-36.1", 2},
			{"apply is 5.7-recommended", "5.7-recommended", "1.20.0", "", "5.7.44-31.65", 2},
			{"current prerelease exceeds latest", "latest", "1.20.0", "5.7.31-99-99", "5.7.44-31.65", 2},
			{"apply is exact version", "8.0.45", "1.20.0", "", "8.0.45-36.1", 2},
		}

		for _, tc := range cases {
			t.Run(fmt.Sprintf("when %s, then returns %s", tc.when, tc.wantPXC), func(t *testing.T) {
				// When
				resp := mustApply(t, c, "pxc-operator", tc.operator, tc.apply, tc.dbVersion)

				// Then
				assert.Equal(t, tc.wantPXC, getVersion(resp.Matrix.Pxc))
				assert.Len(t, resp.Matrix.Pmm, tc.wantPMMs)
			})
		}
	})

	t.Run("case psmdb-operator", func(t *testing.T) {
		cases := []struct {
			when       string
			apply      string
			operator   string
			dbVersion  string
			wantMongod string
		}{
			{"apply is latest", "latest", "1.24.0", "", "8.3.17-5"},
			{"apply is recommended", "recommended", "1.24.0", "", "8.3.17-5"},
			{"apply is 8.3-recommended", "8.3-recommended", "1.24.0", "", "8.3.17-5"},
			{"apply is 8.0-recommended", "8.0-recommended", "1.24.0", "", "8.0.38-16"},
			{"apply is 7.0-recommended", "7.0-recommended", "1.24.0", "", "7.0.48-25"},
			{"apply is exact version", "8.0.38-16", "1.24.0", "", "8.0.38-16"},
		}

		for _, tc := range cases {
			t.Run(fmt.Sprintf("when %s, then returns %s", tc.when, tc.wantMongod), func(t *testing.T) {
				// When
				resp := mustApply(t, c, "psmdb-operator", tc.operator, tc.apply, tc.dbVersion)

				// Then
				assert.Equal(t, tc.wantMongod, getVersion(resp.Matrix.Mongod))
			})
		}
	})

	t.Run("case pg-operator", func(t *testing.T) {
		cases := []struct {
			when        string
			apply       string
			operator    string
			dbVersion   string
			wantPG      string
			wantSidecar string
		}{
			{"apply is latest", "latest", "3.1.1", "", "19.0.1-2", "19.0.1-2"},
			{"apply is recommended", "recommended", "3.1.1", "", "18.7.1-2", "18.7.1-2"},
			{"apply is 19-recommended fallback", "19-recommended", "3.1.1", "", "19.0.1-2", "19.0.1-2"},
			{"current is unsuffixed image", "latest", "3.1.1", "18.7.1", "18.7.1-2", "18.7.1-2"},
			{"current is older 17 rebuild", "latest", "3.1.1", "17.11.1-3", "17.12.1-2", "17.12.1-2"},
			{"apply is 16-latest", "16-latest", "3.1.1", "", "16.16-2", "16.16-2"},
			{"apply is exact rebuild version", "18.7.1-2", "3.1.1", "", "18.7.1-2", "18.7.1-2"},
			{"current includes Percona Distribution suffix", "latest", "2.4.0", "15.7 - Percona Distribution", "15.7", "15.7"},
		}

		for _, tc := range cases {
			t.Run(fmt.Sprintf("when %s, then returns %s with matching sidecars", tc.when, tc.wantPG), func(t *testing.T) {
				// When
				resp := mustApply(t, c, "pg-operator", tc.operator, tc.apply, tc.dbVersion)

				// Then
				assert.Equal(t, tc.wantPG, getVersion(resp.Matrix.Postgresql))
				assert.Equal(t, tc.wantSidecar, getVersion(resp.Matrix.Pgbackrest))
				assert.Equal(t, tc.wantSidecar, getVersion(resp.Matrix.Pgbouncer))
				if len(resp.Matrix.Postgis) > 0 {
					assert.Equal(t, tc.wantSidecar, getVersion(resp.Matrix.Postgis))
				}
			})
		}
	})

	t.Run("case ps-operator", func(t *testing.T) {
		cases := []struct {
			when       string
			apply      string
			operator   string
			wantMySQL  string
			wantRouter string
			wantBackup string
		}{
			{"apply is latest", "latest", "1.3.0", "9.7.2-2", "9.7.2-2.1", "9.7.1-rc1.1"},
			{"apply is recommended", "recommended", "1.3.0", "8.4.11-11", "8.4.11-11.1", "8.4.0-7.1"},
			{"apply is 9.7-recommended fallback", "9.7-recommended", "1.3.0", "9.7.2-2", "9.7.2-2.1", "9.7.1-rc1.1"},
			{"apply is 8.4-recommended", "8.4-recommended", "1.3.0", "8.4.11-11", "8.4.11-11.1", "8.4.0-7.1"},
			{"apply is 8.0-recommended", "8.0-recommended", "1.3.0", "8.0.46-37", "8.0.46-37.1", "8.0.35-36.1"},
			{"apply is older exact 8.4 version", "8.4.10", "1.3.0", "8.4.10-10", "8.4.11-11.1", "8.4.0-7.1"},
		}

		for _, tc := range cases {
			t.Run(fmt.Sprintf("when %s, then returns %s with branch deps", tc.when, tc.wantMySQL), func(t *testing.T) {
				// When
				resp := mustApply(t, c, "ps-operator", tc.operator, tc.apply, "")

				// Then
				assert.Equal(t, tc.wantMySQL, getVersion(resp.Matrix.Mysql))
				assert.Equal(t, tc.wantRouter, getVersion(resp.Matrix.Router))
				assert.Equal(t, tc.wantBackup, getVersion(resp.Matrix.Backup))
			})
		}
	})
}

func TestPmmServerUnimplemented(t *testing.T) {
	c := cli()

	t.Run("when applying pmm-server, then returns error", func(t *testing.T) {
		// Case
		params := &version_service.VersionServiceApplyParams{
			Apply:           "latest",
			OperatorVersion: "1.8.0",
			Product:         "pmm-server",
		}
		params.WithTimeout(2 * time.Second)

		// When
		_, err := c.VersionService.VersionServiceApply(params)

		// Then
		assert.Error(t, err, "error expected - apply should not be implemented for pmm-server")
	})
}

func mustApply(t *testing.T, c *client.APIVersionProto, product, operator, apply, dbVersion string) *models.VersionOperatorVersion {
	t.Helper()
	params := &version_service.VersionServiceApplyParams{
		Apply:           apply,
		OperatorVersion: operator,
		Product:         product,
	}
	params.WithTimeout(2 * time.Second)
	if dbVersion != "" {
		params.DatabaseVersion = &dbVersion
	}

	resp, err := c.VersionService.VersionServiceApply(params)
	require.NoError(t, err, "product=%s operator=%s apply=%s dbVersion=%s", product, operator, apply, dbVersion)
	require.Len(t, resp.Payload.Versions, 1)
	return resp.Payload.Versions[0]
}

func dbVersions(product string, m *models.VersionVersionMatrix) map[string]models.VersionVersion {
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

func branchKey(t *testing.T, product, ver string) string {
	t.Helper()
	sv, err := semver.NewVersion(ver)
	require.NoError(t, err)
	if product == "pg-operator" {
		return fmt.Sprintf("%d", sv.Major())
	}
	return fmt.Sprintf("%d.%d", sv.Major(), sv.Minor())
}

func matrixBranches(t *testing.T, product string, dbMap map[string]models.VersionVersion) map[string]bool {
	t.Helper()
	branches := make(map[string]bool)
	for ver, meta := range dbMap {
		b := branchKey(t, product, ver)
		if meta.Status != nil && *meta.Status == models.VersionStatusRecommended {
			branches[b] = true
		} else if _, exists := branches[b]; !exists {
			branches[b] = false
		}
	}
	return branches
}

func assertSingleFilteredMatrix(t *testing.T, product string, full, applied *models.VersionVersionMatrix) {
	t.Helper()
	assert.Len(t, dbVersions(product, applied), 1)
	assert.Len(t, applied.Operator, 1)

	checkOne := func(name string, src, dst map[string]models.VersionVersion) {
		if len(src) == 0 {
			return
		}
		assert.Len(t, dst, 1, "%s should filter to 1 version", name)
	}

	if len(full.Pmm) > 0 {
		assert.GreaterOrEqual(t, len(applied.Pmm), 1)
		assert.LessOrEqual(t, len(applied.Pmm), 2)
	}

	checkOne("backup", full.Backup, applied.Backup)
	checkOne("proxysql", full.Proxysql, applied.Proxysql)
	checkOne("haproxy", full.Haproxy, applied.Haproxy)
	checkOne("orchestrator", full.Orchestrator, applied.Orchestrator)
	checkOne("router", full.Router, applied.Router)
	checkOne("toolkit", full.Toolkit, applied.Toolkit)
	checkOne("binlog_server", full.BinlogServer, applied.BinlogServer)
	checkOne("log_collector", full.LogCollector, applied.LogCollector)
	checkOne("pgbackrest", full.Pgbackrest, applied.Pgbackrest)
	checkOne("pgbackrest_repo", full.PgbackrestRepo, applied.PgbackrestRepo)
	checkOne("pgbadger", full.Pgbadger, applied.Pgbadger)
	checkOne("pgbouncer", full.Pgbouncer, applied.Pgbouncer)
	checkOne("pgupgrade", full.Pgupgrade, applied.Pgupgrade)
	checkOne("postgis", full.Postgis, applied.Postgis)
}

func getVersion(v map[string]models.VersionVersion) string {
	for k := range v {
		return k
	}
	return ""
}

func cli() *client.APIVersionProto {
	host := "0.0.0.0:11000"
	if h, ok := os.LookupEnv("VS_HOST"); ok {
		host = h + ":11000"
	}

	return client.NewHTTPClientWithConfig(nil, &client.TransportConfig{
		Host:    host,
		Schemes: []string{"http"},
	})
}
