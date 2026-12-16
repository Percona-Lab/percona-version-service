package api_tests

import (
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/Masterminds/semver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Percona-Lab/percona-version-service/client"
	"github.com/Percona-Lab/percona-version-service/client/models"
	"github.com/Percona-Lab/percona-version-service/client/version_service"
)

var operatorProducts = []string{
	"pxc-operator",
	"psmdb-operator",
	"pg-operator",
	"ps-operator",
}

func listOperatorVersions(t *testing.T, c *client.APIVersionProto, product string) []*models.VersionOperatorVersion {
	t.Helper()
	params := &version_service.VersionServiceProductParams{Product: product}
	params.WithTimeout(2 * time.Second)

	resp, err := c.VersionService.VersionServiceProduct(params)
	require.NoError(t, err)
	require.NotEmpty(t, resp.Payload.Versions)

	versions := resp.Payload.Versions
	sort.Slice(versions, func(i, j int) bool {
		vi, errI := semver.NewVersion(versions[i].Operator)
		vj, errJ := semver.NewVersion(versions[j].Operator)
		if errI == nil && errJ == nil {
			return vi.LessThan(vj)
		}
		return versions[i].Operator < versions[j].Operator
	})
	return versions
}

func TestOperatorRouteAllVersions(t *testing.T) {
	c := cli()

	for _, product := range operatorProducts {
		for _, op := range listOperatorVersions(t, c, product) {
			t.Run(fmt.Sprintf("case %s/%s", product, op.Operator), func(t *testing.T) {
				t.Run("when requesting operator route, then returns matching version and required components", func(t *testing.T) {
					// Case
					params := &version_service.VersionServiceOperatorParams{
						OperatorVersion: op.Operator,
						Product:         product,
					}
					params.WithTimeout(2 * time.Second)

					// When
					resp, err := c.VersionService.VersionServiceOperator(params)

					// Then
					require.NoError(t, err)
					require.Len(t, resp.Payload.Versions, 1)

					got := resp.Payload.Versions[0]
					assert.Equal(t, op.Operator, got.Operator)
					assert.Equal(t, product, got.Product)
					require.Len(t, got.Matrix.Operator, 1)
					assert.Equal(t, op.Operator, getVersion(got.Matrix.Operator))

					assertOperatorComponents(t, product, op.Operator, got.Matrix)
				})
			})
		}
	}
}

func assertOperatorComponents(t *testing.T, product, version string, m *models.VersionVersionMatrix) {
	t.Helper()
	sv, err := semver.NewVersion(version)
	require.NoError(t, err)

	switch product {
	case "pxc-operator":
		assert.NotEmpty(t, m.Pxc)
		assert.NotEmpty(t, m.Pmm)
		assert.NotEmpty(t, m.Proxysql)
		assert.NotEmpty(t, m.Backup)
		if version == "1.4.0" {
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

func TestOperatorRoutePMMServer(t *testing.T) {
	c := cli()

	t.Run("when requesting pmm-server 2.19.0, then returns operator entries", func(t *testing.T) {
		// Case
		params := &version_service.VersionServiceOperatorParams{
			OperatorVersion: "2.19.0",
			Product:         "pmm-server",
		}
		params.WithTimeout(2 * time.Second)

		// When
		resp, err := c.VersionService.VersionServiceOperator(params)

		// Then
		require.NoError(t, err)
		require.Len(t, resp.Payload.Versions, 1)
		assert.Len(t, resp.Payload.Versions[0].Matrix.PxcOperator, 1)
		assert.Len(t, resp.Payload.Versions[0].Matrix.PsmdbOperator, 1)
	})
}
