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
			t.Run(product+"/"+op.Operator, func(t *testing.T) {
				for _, apply := range []string{"latest", "recommended"} {
					resp := mustApply(t, c, product, op.Operator, apply, "")
					assertSingleFilteredMatrix(t, product, op.Matrix, resp.Matrix)
				}
			})
		}

		// For the newest release of each product, verify same-branch resolution
		// across every DB branch in its matrix.
		newest := versions[len(versions)-1]
		t.Run(product+"/"+newest.Operator+"/branches", func(t *testing.T) {
			branches := matrixBranches(t, product, dbVersions(product, newest.Matrix))
			for branch, hasRecommended := range branches {
				bySuffix := mustApply(t, c, product, newest.Operator, branch+"-latest", "")
				assertSingleFilteredMatrix(t, product, newest.Matrix, bySuffix.Matrix)
				got := getVersion(dbVersions(product, bySuffix.Matrix))
				assert.Equal(t, branch, branchKey(t, product, got))

				byDBVer := mustApply(t, c, product, newest.Operator, "latest", branch)
				assert.Equal(t, got, getVersion(dbVersions(product, byDBVer.Matrix)))

				if hasRecommended || product == "ps-operator" || product == "pg-operator" {
					rec := mustApply(t, c, product, newest.Operator, branch+"-recommended", "")
					assertSingleFilteredMatrix(t, product, newest.Matrix, rec.Matrix)
					assert.Equal(t, branch, branchKey(t, product, getVersion(dbVersions(product, rec.Matrix))))
				}
			}
		})
	}
}

func TestApplyLatestReleases(t *testing.T) {
	c := cli()

	t.Run("pxc-operator", func(t *testing.T) {
		cases := []struct {
			apply     string
			operator  string
			dbVersion string
			wantPXC   string
			wantPMMs  int
		}{
			{"latest", "1.20.0", "", "8.4.8-8.1", 2},
			{"recommended", "1.20.0", "", "8.4.8-8.1", 2},
			{"8.0-recommended", "1.20.0", "", "8.0.45-36.1", 2},
			{"5.7-recommended", "1.20.0", "", "5.7.44-31.65", 2},
			{"latest", "1.20.0", "5.7.31-99-99", "5.7.44-31.65", 2},
			{"8.0.45", "1.20.0", "", "8.0.45-36.1", 2},
		}

		for _, tc := range cases {
			resp := mustApply(t, c, "pxc-operator", tc.operator, tc.apply, tc.dbVersion)
			assert.Equal(t, tc.wantPXC, getVersion(resp.Matrix.Pxc))
			assert.Len(t, resp.Matrix.Pmm, tc.wantPMMs)
		}
	})

	t.Run("psmdb-operator", func(t *testing.T) {
		cases := []struct {
			apply      string
			operator   string
			dbVersion  string
			wantMongod string
		}{
			{"latest", "1.24.0", "", "8.3.17-5"},
			{"recommended", "1.24.0", "", "8.3.17-5"},
			{"8.3-recommended", "1.24.0", "", "8.3.17-5"},
			{"8.0-recommended", "1.24.0", "", "8.0.38-16"},
			{"7.0-recommended", "1.24.0", "", "7.0.48-25"},
			{"8.0.38-16", "1.24.0", "", "8.0.38-16"},
		}

		for _, tc := range cases {
			resp := mustApply(t, c, "psmdb-operator", tc.operator, tc.apply, tc.dbVersion)
			assert.Equal(t, tc.wantMongod, getVersion(resp.Matrix.Mongod))
		}
	})

	t.Run("pg-operator", func(t *testing.T) {
		cases := []struct {
			apply       string
			operator    string
			dbVersion   string
			wantPG      string
			wantSidecar string
		}{
			{"latest", "3.1.1", "", "19.0.1-2", "19.0.1-2"},
			{"recommended", "3.1.1", "", "18.7.1-2", "18.7.1-2"},
			{"19-recommended", "3.1.1", "", "19.0.1-2", "19.0.1-2"},
			{"latest", "3.1.1", "18.7.1", "18.7.1-2", "18.7.1-2"},
			{"latest", "3.1.1", "17.11.1-3", "17.12.1-2", "17.12.1-2"},
			{"16-latest", "3.1.1", "", "16.16-2", "16.16-2"},
			{"18.7.1-2", "3.1.1", "", "18.7.1-2", "18.7.1-2"},
			{"latest", "2.4.0", "15.7 - Percona Distribution", "15.7", "15.7"},
		}

		for _, tc := range cases {
			resp := mustApply(t, c, "pg-operator", tc.operator, tc.apply, tc.dbVersion)
			assert.Equal(t, tc.wantPG, getVersion(resp.Matrix.Postgresql))
			assert.Equal(t, tc.wantSidecar, getVersion(resp.Matrix.Pgbackrest))
			assert.Equal(t, tc.wantSidecar, getVersion(resp.Matrix.Pgbouncer))
			if len(resp.Matrix.Postgis) > 0 {
				assert.Equal(t, tc.wantSidecar, getVersion(resp.Matrix.Postgis))
			}
		}
	})

	t.Run("ps-operator", func(t *testing.T) {
		cases := []struct {
			apply      string
			operator   string
			wantMySQL  string
			wantRouter string
			wantBackup string
		}{
			{"latest", "1.3.0", "9.7.2-2", "9.7.2-2.1", "9.7.1-rc1.1"},
			{"recommended", "1.3.0", "8.4.11-11", "8.4.11-11.1", "8.4.0-7.1"},
			{"9.7-recommended", "1.3.0", "9.7.2-2", "9.7.2-2.1", "9.7.1-rc1.1"},
			{"8.4-recommended", "1.3.0", "8.4.11-11", "8.4.11-11.1", "8.4.0-7.1"},
			{"8.0-recommended", "1.3.0", "8.0.46-37", "8.0.46-37.1", "8.0.35-36.1"},
			{"8.4.10", "1.3.0", "8.4.10-10", "8.4.11-11.1", "8.4.0-7.1"},
		}

		for _, tc := range cases {
			resp := mustApply(t, c, "ps-operator", tc.operator, tc.apply, "")
			assert.Equal(t, tc.wantMySQL, getVersion(resp.Matrix.Mysql))
			assert.Equal(t, tc.wantRouter, getVersion(resp.Matrix.Router))
			assert.Equal(t, tc.wantBackup, getVersion(resp.Matrix.Backup))
		}
	})
}

func TestPmmServerUnimplemented(t *testing.T) {
	c := cli()

	params := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "1.8.0",
		Product:         "pmm-server",
	}
	params.WithTimeout(2 * time.Second)

	_, err := c.VersionService.VersionServiceApply(params)
	assert.Error(t, err, "error expected - apply should not be implemented for pmm-server")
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
