package api_tests

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/Percona-Lab/percona-version-service/client"
	"github.com/Percona-Lab/percona-version-service/client/models"
	"github.com/Percona-Lab/percona-version-service/client/version_service"
)

func TestApplyShouldReturnJustOneVersion(t *testing.T) {
	cli := cli()

	pxcParams := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "1.20.0",
		Product:         "pxc-operator",
	}
	pxcParams.WithTimeout(2 * time.Second)

	pxcResp, err := cli.VersionService.VersionServiceApply(pxcParams)
	assert.NoError(t, err)

	assert.Len(t, pxcResp.Payload.Versions, 1)
	assert.Len(t, pxcResp.Payload.Versions[0].Matrix.Pxc, 1)
	assert.Len(t, pxcResp.Payload.Versions[0].Matrix.Backup, 1)
	assert.Len(t, pxcResp.Payload.Versions[0].Matrix.Proxysql, 1)
	assert.Len(t, pxcResp.Payload.Versions[0].Matrix.Pmm, 2)
	assert.Len(t, pxcResp.Payload.Versions[0].Matrix.Haproxy, 1)
	assert.Len(t, pxcResp.Payload.Versions[0].Matrix.LogCollector, 1)
	assert.Len(t, pxcResp.Payload.Versions[0].Matrix.Operator, 1)

	psmdbParams := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "1.24.0",
		Product:         "psmdb-operator",
	}
	psmdbParams.WithTimeout(2 * time.Second)

	psmdbResp, err := cli.VersionService.VersionServiceApply(psmdbParams)
	assert.NoError(t, err)

	assert.Len(t, psmdbResp.Payload.Versions, 1)
	assert.Len(t, psmdbResp.Payload.Versions[0].Matrix.Mongod, 1)
	assert.Len(t, psmdbResp.Payload.Versions[0].Matrix.Backup, 1)
	assert.Len(t, psmdbResp.Payload.Versions[0].Matrix.Pmm, 1)
	assert.Len(t, psmdbResp.Payload.Versions[0].Matrix.LogCollector, 1)
	assert.Len(t, psmdbResp.Payload.Versions[0].Matrix.Operator, 1)

	pgParams := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "3.1.2",
		Product:         "pg-operator",
	}
	pgParams.WithTimeout(2 * time.Second)

	pgResp, err := cli.VersionService.VersionServiceApply(pgParams)
	assert.NoError(t, err)

	assert.Len(t, pgResp.Payload.Versions, 1)
	assert.Len(t, pgResp.Payload.Versions[0].Matrix.Postgresql, 1)
	assert.Len(t, pgResp.Payload.Versions[0].Matrix.Pmm, 1)
	assert.Len(t, pgResp.Payload.Versions[0].Matrix.Pgbackrest, 1)
	assert.Len(t, pgResp.Payload.Versions[0].Matrix.Pgbouncer, 1)
	assert.Len(t, pgResp.Payload.Versions[0].Matrix.Postgis, 1)
	assert.Len(t, pgResp.Payload.Versions[0].Matrix.Operator, 1)
	assert.Len(t, pgResp.Payload.Versions[0].Matrix.Pgupgrade, 1)
	assert.Len(t, pgResp.Payload.Versions[0].Matrix.LogCollector, 1)

	psParams := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "1.3.1",
		Product:         "ps-operator",
	}
	psParams.WithTimeout(2 * time.Second)

	psResp, err := cli.VersionService.VersionServiceApply(psParams)
	assert.NoError(t, err)

	assert.Len(t, psResp.Payload.Versions, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.Mysql, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.Pmm, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.Backup, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.Orchestrator, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.Router, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.Operator, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.Haproxy, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.Toolkit, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.BinlogServer, 1)
	assert.Len(t, psResp.Payload.Versions[0].Matrix.LogCollector, 1)
}

func TestApplyPxcShouldReturnSameMajorVersion(t *testing.T) {
	cli := cli()

	pxcParams := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "1.20.0",
		Product:         "pxc-operator",
	}
	pxcParams.WithTimeout(2 * time.Second)

	for _, v := range []string{"5.7", "8.0", "8.4"} {
		pxcParams.DatabaseVersion = &v
		pxcResp, err := cli.VersionService.VersionServiceApply(pxcParams)
		assert.NoError(t, err)

		k := getVersion(pxcResp.Payload.Versions[0].Matrix.Pxc)
		assert.True(t, strings.HasPrefix(k, v))
	}
}

func TestApplyPsmdbShouldReturnSameMajorVersion(t *testing.T) {
	cli := cli()

	psmdbParams := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "1.24.0",
		Product:         "psmdb-operator",
	}
	psmdbParams.WithTimeout(2 * time.Second)

	for _, v := range []string{"8.3", "8.0", "7.0"} {
		psmdbParams.DatabaseVersion = &v
		psmdbResp, err := cli.VersionService.VersionServiceApply(psmdbParams)
		assert.NoError(t, err)

		k := getVersion(psmdbResp.Payload.Versions[0].Matrix.Mongod)
		assert.True(t, strings.HasPrefix(k, v))
	}
}

func TestApplyPgShouldReturnSameMajorVersion(t *testing.T) {
	cli := cli()

	pgParams := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "3.1.2",
		Product:         "pg-operator",
	}
	pgParams.WithTimeout(2 * time.Second)

	for _, v := range []string{"14.0", "15.0", "16.0", "17.0", "18.0", "19.0"} {
		pgParams.DatabaseVersion = &v
		pgResp, err := cli.VersionService.VersionServiceApply(pgParams)
		assert.NoError(t, err)

		k := getVersion(pgResp.Payload.Versions[0].Matrix.Postgresql)
		assert.True(t, strings.HasPrefix(k, strings.Split(v, ".")[0]))
	}
}

func TestApplyPsShouldReturnSameMajorVersion(t *testing.T) {
	cli := cli()

	params := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "1.3.1",
		Product:         "ps-operator",
	}
	params.WithTimeout(2 * time.Second)

	for _, v := range []string{"8.0", "8.4", "9.7"} {
		params.DatabaseVersion = &v
		resp, err := cli.VersionService.VersionServiceApply(params)
		assert.NoError(t, err)

		k := getVersion(resp.Payload.Versions[0].Matrix.Mysql)
		assert.True(t, strings.HasPrefix(k, strings.Split(v, ".")[0]))
	}
}

func TestApplyPxcReturnedVersions(t *testing.T) {
	cli := cli()

	v57 := "5.7"
	v80 := "8.0"
	v84 := "8.4"
	vPreRel := "5.7.31-99-99"

	cases := []struct {
		apply     string
		operator  string
		dbVersion *string
		version   string
	}{
		// test latest
		{"latest", "1.20.0", nil, "8.4.8-8.1"},
		{"latest", "1.19.1", nil, "8.4.7-7.1"},
		{"latest", "1.19.0", nil, "8.4.7-7.1"},
		{"latest", "1.18.0", nil, "8.4.5-5.1"},
		{"latest", "1.17.0", nil, "8.0.41-32.1"},
		{"latest", "1.16.1", nil, "8.0.39-30.1"},
		{"latest", "1.16.0", nil, "8.0.39-30.1"},
		{"latest", "1.15.1", nil, "8.0.36-28.1"},
		{"latest", "1.15.0", nil, "8.0.36-28.1"},
		{"latest", "1.14.1", nil, "8.0.36-28.1"},
		{"latest", "1.14.0", nil, "8.0.36-28.1"},
		{"latest", "1.13.0", nil, "8.0.32-24.2"},
		{"latest", "1.12.0", nil, "8.0.31-23.2"},
		{"latest", "1.11.0", nil, "8.0.27-18.1"},
		{"latest", "1.10.0", nil, "8.0.25-15.1"},
		{"latest", "1.9.0", nil, "8.0.23-14.1"},
		{"latest", "1.8.0", nil, "8.0.22-13.1"},
		{"latest", "1.7.0", nil, "8.0.21-12.1"},
		{"latest", "1.6.0", nil, "8.0.20-11.2"},
		{"latest", "1.5.0", nil, "8.0.20-11.2"},
		{"latest", "1.4.0", nil, "8.0.18-9.3"},
		{"latest", "1.20.0", &v84, "8.4.8-8.1"},
		{"latest", "1.19.1", &v84, "8.4.7-7.1"},
		{"latest", "1.19.0", &v84, "8.4.7-7.1"},
		{"latest", "1.20.0", &v80, "8.0.45-36.1"},
		{"latest", "1.19.1", &v80, "8.0.44-35.1"},
		{"latest", "1.19.0", &v80, "8.0.44-35.1"},
		{"latest", "1.18.0", &v80, "8.0.42-33.1"},
		{"latest", "1.20.0", &v57, "5.7.44-31.65"},
		{"latest", "1.19.1", &v57, "5.7.44-31.65"},
		{"latest", "1.19.0", &v57, "5.7.44-31.65"},
		{"latest", "1.18.0", &v57, "5.7.44-31.65"},
		{"latest", "1.17.0", &v57, "5.7.44-31.65"},
		{"latest", "1.16.1", &v57, "5.7.44-31.65"},
		{"latest", "1.16.0", &v57, "5.7.44-31.65"},
		{"latest", "1.15.1", &v57, "5.7.44-31.65"},
		{"latest", "1.15.0", &v57, "5.7.44-31.65"},
		{"latest", "1.14.1", &v57, "5.7.44-31.65"},
		{"latest", "1.14.0", &v57, "5.7.44-31.65"},
		{"latest", "1.13.0", &v57, "5.7.42-31.65"},
		{"latest", "1.12.0", &v57, "5.7.39-31.61"},
		{"latest", "1.11.0", &v57, "5.7.36-31.55"},
		{"latest", "1.10.0", &v57, "5.7.35-31.53"},
		{"latest", "1.9.0", &v57, "5.7.34-31.51"},
		{"latest", "1.8.0", &v57, "5.7.33-31.49"},
		{"latest", "1.7.0", &v57, "5.7.32-31.47"},
		{"latest", "1.6.0", &v57, "5.7.31-31.45.2"},
		{"latest", "1.5.0", &v57, "5.7.31-31.45.2"},
		{"latest", "1.4.0", &v57, "5.7.28-31.41.2"},

		// test latest when prerelease part in current version is bigger than in latest
		{"latest", "1.20.0", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.19.1", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.19.0", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.18.0", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.17.0", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.16.1", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.16.0", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.15.1", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.15.0", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.14.1", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.14.0", &vPreRel, "5.7.44-31.65"},
		{"latest", "1.13.0", &vPreRel, "5.7.42-31.65"},
		{"latest", "1.12.0", &vPreRel, "5.7.39-31.61"},
		{"latest", "1.11.0", &vPreRel, "5.7.36-31.55"},
		{"latest", "1.10.0", &vPreRel, "5.7.35-31.53"},
		{"latest", "1.9.0", &vPreRel, "5.7.34-31.51"},
		{"latest", "1.8.0", &vPreRel, "5.7.33-31.49"},
		{"latest", "1.7.0", &vPreRel, "5.7.32-31.47"},
		{"latest", "1.6.0", &vPreRel, "5.7.31-31.45.2"},
		{"latest", "1.5.0", &vPreRel, "5.7.31-31.45.2"},

		// test recommended
		{"recommended", "1.20.0", nil, "8.4.8-8.1"},
		{"recommended", "1.19.1", nil, "8.4.7-7.1"},
		{"recommended", "1.19.0", nil, "8.4.7-7.1"},
		{"recommended", "1.18.0", nil, "8.0.42-33.1"},
		{"recommended", "1.17.0", nil, "8.0.41-32.1"},
		{"recommended", "1.16.1", nil, "8.0.39-30.1"},
		{"recommended", "1.16.0", nil, "8.0.39-30.1"},
		{"recommended", "1.15.1", nil, "8.0.36-28.1"},
		{"recommended", "1.15.0", nil, "8.0.36-28.1"},
		{"recommended", "1.14.1", nil, "8.0.36-28.1"},
		{"recommended", "1.14.0", nil, "8.0.36-28.1"},
		{"recommended", "1.13.0", nil, "8.0.32-24.2"},
		{"recommended", "1.12.0", nil, "8.0.31-23.2"},
		{"recommended", "1.11.0", nil, "8.0.27-18.1"},
		{"recommended", "1.10.0", nil, "8.0.25-15.1"},
		{"recommended", "1.9.0", nil, "8.0.23-14.1"},
		{"recommended", "1.8.0", nil, "8.0.22-13.1"},
		{"recommended", "1.7.0", nil, "8.0.21-12.1"},
		{"recommended", "1.6.0", nil, "8.0.20-11.2"},
		{"recommended", "1.5.0", nil, "8.0.20-11.2"},
		{"recommended", "1.4.0", nil, "8.0.18-9.3"},
		{"recommended", "1.20.0", &v84, "8.4.8-8.1"},
		{"recommended", "1.19.1", &v84, "8.4.7-7.1"},
		{"recommended", "1.19.0", &v84, "8.4.7-7.1"},
		{"recommended", "1.20.0", &v80, "8.0.45-36.1"},
		{"recommended", "1.19.1", &v80, "8.0.44-35.1"},
		{"recommended", "1.19.0", &v80, "8.0.44-35.1"},
		{"recommended", "1.18.0", &v80, "8.0.42-33.1"},
		{"recommended", "1.20.0", &v57, "5.7.44-31.65"},
		{"recommended", "1.19.1", &v57, "5.7.44-31.65"},
		{"recommended", "1.19.0", &v57, "5.7.44-31.65"},
		{"recommended", "1.18.0", &v57, "5.7.44-31.65"},
		{"recommended", "1.17.0", &v57, "5.7.44-31.65"},
		{"recommended", "1.16.1", &v57, "5.7.44-31.65"},
		{"recommended", "1.16.0", &v57, "5.7.44-31.65"},
		{"recommended", "1.15.1", &v57, "5.7.44-31.65"},
		{"recommended", "1.15.0", &v57, "5.7.44-31.65"},
		{"recommended", "1.14.1", &v57, "5.7.44-31.65"},
		{"recommended", "1.14.0", &v57, "5.7.44-31.65"},
		{"recommended", "1.13.0", &v57, "5.7.42-31.65"},
		{"recommended", "1.12.0", &v57, "5.7.39-31.61"},
		{"recommended", "1.11.0", &v57, "5.7.36-31.55"},
		{"recommended", "1.10.0", &v57, "5.7.35-31.53"},
		{"recommended", "1.9.0", &v57, "5.7.34-31.51"},
		{"recommended", "1.8.0", &v57, "5.7.33-31.49"},
		{"recommended", "1.7.0", &v57, "5.7.32-31.47"},
		{"recommended", "1.6.0", &v57, "5.7.31-31.45.2"},
		{"recommended", "1.5.0", &v57, "5.7.31-31.45.2"},
		{"recommended", "1.4.0", &v57, "5.7.28-31.41.2"},

		// test exact
		{"5.7.36-31.55", "1.20.0", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.19.1", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.19.0", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.18.0", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.17.0", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.16.1", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.16.0", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.15.1", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.15.0", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.14.1", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.14.0", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.13.0", nil, "5.7.36-31.55"},
		{"5.7.36-31.55", "1.12.0", nil, "5.7.36-31.55"},
		{"5.7.28-31.41.2", "1.11.0", nil, "5.7.28-31.41.2"},
		{"5.7.28-31.41.2", "1.10.0", nil, "5.7.28-31.41.2"},
		{"5.7.28-31.41.2", "1.9.0", nil, "5.7.28-31.41.2"},
		{"5.7.28-31.41.2", "1.8.0", nil, "5.7.28-31.41.2"},
		{"5.7.28-31.41.2", "1.7.0", nil, "5.7.28-31.41.2"},
		{"5.7.28-31.41.2", "1.6.0", nil, "5.7.28-31.41.2"},
		{"5.7.28-31.41.2", "1.5.0", nil, "5.7.28-31.41.2"},
		{"5.7.28-31.41.2", "1.4.0", nil, "5.7.28-31.41.2"},
		{"8.4.8-8.1", "1.20.0", nil, "8.4.8-8.1"},
		{"8.4.7-7.1", "1.19.1", nil, "8.4.7-7.1"},
		{"8.4.7-7.1", "1.19.0", nil, "8.4.7-7.1"},
		{"8.4.5-5.1", "1.18.0", nil, "8.4.5-5.1"},
		{"8.0.45-36.1", "1.20.0", nil, "8.0.45-36.1"},
		{"8.0.44-35.1", "1.19.1", nil, "8.0.44-35.1"},
		{"8.0.44-35.1", "1.19.0", nil, "8.0.44-35.1"},
		{"8.0.36-28.1", "1.18.0", nil, "8.0.36-28.1"},
		{"8.0.36-28.1", "1.17.0", nil, "8.0.36-28.1"},
		{"8.0.36-28.1", "1.16.1", nil, "8.0.36-28.1"},
		{"8.0.36-28.1", "1.16.0", nil, "8.0.36-28.1"},
		{"8.0.29-21.1", "1.15.1", nil, "8.0.29-21.1"},
		{"8.0.29-21.1", "1.15.0", nil, "8.0.29-21.1"},
		{"8.0.29-21.1", "1.14.1", nil, "8.0.29-21.1"},
		{"8.0.29-21.1", "1.14.0", nil, "8.0.29-21.1"},
		{"8.0.29-21.1", "1.13.0", nil, "8.0.29-21.1"},
		{"8.0.27-18.1", "1.12.0", nil, "8.0.27-18.1"},
		{"8.0.19-10.1", "1.11.0", nil, "8.0.19-10.1"},
		{"8.0.19-10.1", "1.10.0", nil, "8.0.19-10.1"},
		{"8.0.19-10.1", "1.9.0", nil, "8.0.19-10.1"},
		{"8.0.19-10.1", "1.8.0", nil, "8.0.19-10.1"},
		{"8.0.19-10.1", "1.7.0", nil, "8.0.19-10.1"},
		{"8.0.19-10.1", "1.6.0", nil, "8.0.19-10.1"},
		{"8.0.19-10.1", "1.5.0", nil, "8.0.19-10.1"},
		{"8.0.18-9.3", "1.4.0", nil, "8.0.18-9.3"},

		//test with suffix
		{"8.4-latest", "1.20.0", nil, "8.4.8-8.1"},
		{"8.4-latest", "1.19.1", nil, "8.4.7-7.1"},
		{"8.4-latest", "1.19.0", nil, "8.4.7-7.1"},
		{"8.4-latest", "1.18.0", nil, "8.4.5-5.1"},
		{"8.0-latest", "1.20.0", nil, "8.0.45-36.1"},
		{"8.0-latest", "1.19.1", nil, "8.0.44-35.1"},
		{"8.0-latest", "1.19.0", nil, "8.0.44-35.1"},
		{"8.0-latest", "1.18.0", nil, "8.0.42-33.1"},
		{"8.0-latest", "1.17.0", nil, "8.0.41-32.1"},
		{"8.0-latest", "1.16.1", nil, "8.0.39-30.1"},
		{"8.0-latest", "1.16.0", nil, "8.0.39-30.1"},
		{"8.0-latest", "1.15.1", nil, "8.0.36-28.1"},
		{"8.0-latest", "1.15.0", nil, "8.0.36-28.1"},
		{"8.0-latest", "1.14.1", nil, "8.0.36-28.1"},
		{"8.0-latest", "1.14.0", nil, "8.0.36-28.1"},
		{"8.0-latest", "1.13.0", nil, "8.0.32-24.2"},
		{"8.0-latest", "1.12.0", nil, "8.0.31-23.2"},
		{"8.0-latest", "1.11.0", nil, "8.0.27-18.1"},
		{"8.0-latest", "1.10.0", nil, "8.0.25-15.1"},
		{"8.0-latest", "1.9.0", nil, "8.0.23-14.1"},
		{"8.0-latest", "1.8.0", nil, "8.0.22-13.1"},
		{"8.0-latest", "1.7.0", nil, "8.0.21-12.1"},
		{"8.0-latest", "1.6.0", nil, "8.0.20-11.2"},
		{"8.0-latest", "1.5.0", nil, "8.0.20-11.2"},
		{"8.0-latest", "1.4.0", nil, "8.0.18-9.3"},
		{"5.7-latest", "1.20.0", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.19.1", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.19.0", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.18.0", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.17.0", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.16.1", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.16.0", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.15.1", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.15.0", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.14.1", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.14.0", nil, "5.7.44-31.65"},
		{"5.7-latest", "1.13.0", nil, "5.7.42-31.65"},
		{"5.7-latest", "1.12.0", nil, "5.7.39-31.61"},
		{"5.7-latest", "1.11.0", nil, "5.7.36-31.55"},
		{"5.7-latest", "1.10.0", nil, "5.7.35-31.53"},
		{"5.7-latest", "1.9.0", nil, "5.7.34-31.51"},
		{"5.7-latest", "1.8.0", nil, "5.7.33-31.49"},
		{"5.7-latest", "1.7.0", nil, "5.7.32-31.47"},
		{"5.7-latest", "1.6.0", nil, "5.7.31-31.45.2"},
		{"5.7-latest", "1.5.0", nil, "5.7.31-31.45.2"},
		{"5.7-latest", "1.4.0", nil, "5.7.28-31.41.2"},
		{"8.4-recommended", "1.20.0", nil, "8.4.8-8.1"},
		{"8.4-recommended", "1.19.1", nil, "8.4.7-7.1"},
		{"8.4-recommended", "1.19.0", nil, "8.4.7-7.1"},
		// 8.4-recommended is skipped for 1.18.0 and earlier as not recommended at that time
		{"8.0-recommended", "1.20.0", nil, "8.0.45-36.1"},
		{"8.0-recommended", "1.19.1", nil, "8.0.44-35.1"},
		{"8.0-recommended", "1.19.0", nil, "8.0.44-35.1"},
		{"8.0-recommended", "1.18.0", nil, "8.0.42-33.1"},
		{"8.0-recommended", "1.17.0", nil, "8.0.41-32.1"},
		{"8.0-recommended", "1.16.1", nil, "8.0.39-30.1"},
		{"8.0-recommended", "1.16.0", nil, "8.0.39-30.1"},
		{"8.0-recommended", "1.15.1", nil, "8.0.36-28.1"},
		{"8.0-recommended", "1.15.0", nil, "8.0.36-28.1"},
		{"8.0-recommended", "1.14.1", nil, "8.0.36-28.1"},
		{"8.0-recommended", "1.14.0", nil, "8.0.36-28.1"},
		{"8.0-recommended", "1.13.0", nil, "8.0.32-24.2"},
		{"8.0-recommended", "1.12.0", nil, "8.0.31-23.2"},
		{"8.0-recommended", "1.11.0", nil, "8.0.27-18.1"},
		{"8.0-recommended", "1.10.0", nil, "8.0.25-15.1"},
		{"8.0-recommended", "1.9.0", nil, "8.0.23-14.1"},
		{"8.0-recommended", "1.8.0", nil, "8.0.22-13.1"},
		{"8.0-recommended", "1.7.0", nil, "8.0.21-12.1"},
		{"8.0-recommended", "1.6.0", nil, "8.0.20-11.2"},
		{"8.0-recommended", "1.5.0", nil, "8.0.20-11.2"},
		{"8.0-recommended", "1.4.0", nil, "8.0.18-9.3"},
		{"5.7-recommended", "1.20.0", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.19.1", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.19.0", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.18.0", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.17.0", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.16.1", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.16.0", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.15.1", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.15.0", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.14.1", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.14.0", nil, "5.7.44-31.65"},
		{"5.7-recommended", "1.13.0", nil, "5.7.42-31.65"},
		{"5.7-recommended", "1.12.0", nil, "5.7.39-31.61"},
		{"5.7-recommended", "1.11.0", nil, "5.7.36-31.55"},
		{"5.7-recommended", "1.10.0", nil, "5.7.35-31.53"},
		{"5.7-recommended", "1.9.0", nil, "5.7.34-31.51"},
		{"5.7-recommended", "1.8.0", nil, "5.7.33-31.49"},
		{"5.7-recommended", "1.7.0", nil, "5.7.32-31.47"},
		{"5.7-recommended", "1.6.0", nil, "5.7.31-31.45.2"},
		{"5.7-recommended", "1.5.0", nil, "5.7.31-31.45.2"},
		{"5.7-recommended", "1.4.0", nil, "5.7.28-31.41.2"},
	}

	for _, c := range cases {
		params := &version_service.VersionServiceApplyParams{
			Apply:           c.apply,
			OperatorVersion: c.operator,
			Product:         "pxc-operator",
		}
		params.WithTimeout(2 * time.Second)
		if c.dbVersion != nil {
			params.DatabaseVersion = c.dbVersion
		}

		resp, err := cli.VersionService.VersionServiceApply(params)
		assert.NoError(t, err)

		v := getVersion(resp.Payload.Versions[0].Matrix.Pxc)
		assert.Equal(t, c.version, v)
	}
}

func TestApplyPsmdbReturnedVersions(t *testing.T) {
	cli := cli()

	v36 := "3.6"
	v40 := "4.0"
	v42 := "4.2"
	v44 := "4.4"
	v50 := "5.0"
	v60 := "6.0"
	v70 := "7.0"
	v80 := "8.0"
	v83 := "8.3"

	cases := []struct {
		apply     string
		operator  string
		dbVersion *string
		version   string
	}{
		// test latest
		{"latest", "1.24.0", nil, "8.3.17-5"},
		{"latest", "1.23.1", nil, "8.0.32-14"},
		{"latest", "1.23.0", nil, "8.0.26-11"},
		{"latest", "1.22.0", nil, "8.0.19-7"},
		{"latest", "1.21.2", nil, "8.0.17-6"},
		{"latest", "1.21.1", nil, "8.0.12-4"},
		{"latest", "1.21.0", nil, "8.0.12-4"},
		{"latest", "1.20.1", nil, "8.0.8-3"},
		{"latest", "1.20.0", nil, "8.0.8-3"},
		{"latest", "1.19.1", nil, "8.0.4-1"},
		{"latest", "1.19.0", nil, "8.0.4-1"},
		{"latest", "1.18.0", nil, "7.0.14-8"},
		{"latest", "1.17.0", nil, "7.0.12-7"},
		{"latest", "1.16.2", nil, "7.0.8-5"},
		{"latest", "1.16.1", nil, "7.0.8-5"},
		{"latest", "1.16.0", nil, "7.0.8-5"},
		{"latest", "1.15.0", nil, "6.0.9-7"},
		{"latest", "1.14.0", nil, "6.0.5-4"},
		{"latest", "1.13.0", nil, "5.0.11-10"},
		{"latest", "1.12.0", nil, "5.0.7-6"},
		{"latest", "1.11.0", nil, "5.0.4-3"},
		{"latest", "1.10.0", nil, "5.0.2-1"},
		{"latest", "1.9.0", nil, "4.4.6-8"},
		{"latest", "1.8.0", nil, "4.4.5-7"},
		{"latest", "1.7.0", nil, "4.4.3-5"},
		{"latest", "1.6.0", nil, "4.4.2-4"},
		{"latest", "1.5.0", nil, "4.2.8-8"},
		{"latest", "1.24.0", &v83, "8.3.17-5"},
		{"latest", "1.24.0", &v80, "8.0.38-16"},
		{"latest", "1.23.1", &v80, "8.0.32-14"},
		{"latest", "1.23.0", &v80, "8.0.26-11"},
		{"latest", "1.22.0", &v80, "8.0.19-7"},
		{"latest", "1.21.2", &v80, "8.0.17-6"},
		{"latest", "1.21.1", &v80, "8.0.12-4"},
		{"latest", "1.21.0", &v80, "8.0.12-4"},
		{"latest", "1.20.1", &v80, "8.0.8-3"},
		{"latest", "1.20.0", &v80, "8.0.8-3"},
		{"latest", "1.19.1", &v80, "8.0.4-1"},
		{"latest", "1.19.0", &v80, "8.0.4-1"},
		{"latest", "1.24.0", &v70, "7.0.48-25"},
		{"latest", "1.23.1", &v70, "7.0.43-23"},
		{"latest", "1.23.0", &v70, "7.0.37-20"},
		{"latest", "1.22.0", &v70, "7.0.30-16"},
		{"latest", "1.21.2", &v70, "7.0.28-15"},
		{"latest", "1.21.1", &v70, "7.0.24-13"},
		{"latest", "1.21.0", &v70, "7.0.24-13"},
		{"latest", "1.20.1", &v70, "7.0.18-11"},
		{"latest", "1.20.0", &v70, "7.0.18-11"},
		{"latest", "1.19.1", &v70, "7.0.15-9"},
		{"latest", "1.19.0", &v70, "7.0.15-9"},
		{"latest", "1.18.0", &v70, "7.0.14-8"},
		{"latest", "1.17.0", &v70, "7.0.12-7"},
		{"latest", "1.16.2", &v70, "7.0.8-5"},
		{"latest", "1.16.1", &v70, "7.0.8-5"},
		{"latest", "1.16.0", &v70, "7.0.8-5"},
		{"latest", "1.23.1", &v60, "6.0.29-23"},
		{"latest", "1.23.0", &v60, "6.0.29-23"},
		{"latest", "1.22.0", &v60, "6.0.27-21"},
		{"latest", "1.21.2", &v60, "6.0.27-21"},
		{"latest", "1.21.1", &v60, "6.0.25-20"},
		{"latest", "1.21.0", &v60, "6.0.25-20"},
		{"latest", "1.20.1", &v60, "6.0.21-18"},
		{"latest", "1.20.0", &v60, "6.0.21-18"},
		{"latest", "1.19.1", &v60, "6.0.19-16"},
		{"latest", "1.19.0", &v60, "6.0.19-16"},
		{"latest", "1.18.0", &v60, "6.0.18-15"},
		{"latest", "1.17.0", &v60, "6.0.16-13"},
		{"latest", "1.16.2", &v60, "6.0.15-12"},
		{"latest", "1.16.1", &v60, "6.0.15-12"},
		{"latest", "1.16.0", &v60, "6.0.15-12"},
		{"latest", "1.18.0", &v50, "5.0.29-25"},
		{"latest", "1.17.0", &v50, "5.0.28-24"},
		{"latest", "1.16.2", &v50, "5.0.26-22"},
		{"latest", "1.16.1", &v50, "5.0.26-22"},
		{"latest", "1.16.0", &v50, "5.0.26-22"},
		{"latest", "1.15.0", &v50, "5.0.20-17"},
		{"latest", "1.14.0", &v50, "5.0.15-13"},
		{"latest", "1.13.0", &v50, "5.0.11-10"},
		{"latest", "1.12.0", &v50, "5.0.7-6"},
		{"latest", "1.15.0", &v44, "4.4.24-23"},
		{"latest", "1.14.0", &v44, "4.4.19-19"},
		{"latest", "1.13.0", &v44, "4.4.16-16"},
		{"latest", "1.12.0", &v44, "4.4.13-13"},
		{"latest", "1.11.0", &v44, "4.4.10-11"},
		{"latest", "1.10.0", &v44, "4.4.8-9"},
		{"latest", "1.9.0", &v44, "4.4.6-8"},
		{"latest", "1.8.0", &v44, "4.4.5-7"},
		{"latest", "1.7.0", &v44, "4.4.3-5"},
		{"latest", "1.6.0", &v44, "4.4.2-4"},
		{"latest", "1.13.0", &v42, "4.2.22-22"},
		{"latest", "1.12.0", &v42, "4.2.19-19"},
		{"latest", "1.11.0", &v42, "4.2.17-17"},
		{"latest", "1.10.0", &v42, "4.2.15-16"},
		{"latest", "1.9.0", &v42, "4.2.14-15"},
		{"latest", "1.8.0", &v42, "4.2.13-14"},
		{"latest", "1.7.0", &v42, "4.2.12-13"},
		{"latest", "1.6.0", &v42, "4.2.11-12"},
		{"latest", "1.5.0", &v42, "4.2.8-8"},
		{"latest", "1.11.0", &v40, "4.0.27-22"},
		{"latest", "1.10.0", &v40, "4.0.26-21"},
		{"latest", "1.9.0", &v40, "4.0.25-20"},
		{"latest", "1.8.0", &v40, "4.0.23-18"},
		{"latest", "1.7.0", &v40, "4.0.22-17"},
		{"latest", "1.6.0", &v40, "4.0.21-15"},
		{"latest", "1.5.0", &v40, "4.0.20-13"},
		{"latest", "1.8.0", &v36, "3.6.23-13.0"},
		{"latest", "1.7.0", &v36, "3.6.21-10.0"},
		{"latest", "1.6.0", &v36, "3.6.21-10.0"},
		{"latest", "1.5.0", &v36, "3.6.19-7.0"},

		// test recommended
		{"recommended", "1.24.0", nil, "8.3.17-5"},
		{"recommended", "1.23.1", nil, "8.0.32-14"},
		{"recommended", "1.23.0", nil, "8.0.26-11"},
		{"recommended", "1.22.0", nil, "8.0.19-7"},
		{"recommended", "1.21.2", nil, "8.0.17-6"},
		{"recommended", "1.21.1", nil, "8.0.12-4"},
		{"recommended", "1.21.0", nil, "8.0.12-4"},
		{"recommended", "1.20.1", nil, "7.0.18-11"},
		{"recommended", "1.20.0", nil, "7.0.18-11"},
		{"recommended", "1.19.1", nil, "7.0.15-9"},
		{"recommended", "1.19.0", nil, "7.0.15-9"},
		{"recommended", "1.18.0", nil, "7.0.14-8"},
		{"recommended", "1.17.0", nil, "7.0.12-7"},
		{"recommended", "1.16.2", nil, "7.0.8-5"},
		{"recommended", "1.16.1", nil, "7.0.8-5"},
		{"recommended", "1.16.0", nil, "7.0.8-5"},
		{"recommended", "1.15.0", nil, "6.0.9-7"},
		{"recommended", "1.14.0", nil, "6.0.5-4"},
		{"recommended", "1.13.0", nil, "5.0.11-10"},
		{"recommended", "1.12.0", nil, "5.0.7-6"},
		{"recommended", "1.11.0", nil, "4.4.10-11"},
		{"recommended", "1.10.0", nil, "4.4.8-9"},
		{"recommended", "1.9.0", nil, "4.4.6-8"},
		{"recommended", "1.8.0", nil, "4.4.5-7"},
		{"recommended", "1.7.0", nil, "4.4.3-5"},
		{"recommended", "1.6.0", nil, "4.4.2-4"},
		{"recommended", "1.5.0", nil, "4.2.8-8"},
		{"recommended", "1.24.0", &v83, "8.3.17-5"},
		{"recommended", "1.24.0", &v80, "8.0.38-16"},
		{"recommended", "1.23.1", &v80, "8.0.32-14"},
		{"recommended", "1.23.0", &v80, "8.0.26-11"},
		{"recommended", "1.22.0", &v80, "8.0.19-7"},
		{"recommended", "1.21.2", &v80, "8.0.17-6"},
		{"recommended", "1.21.1", &v80, "8.0.12-4"},
		{"recommended", "1.21.0", &v80, "8.0.12-4"},
		{"recommended", "1.24.0", &v70, "7.0.48-25"},
		{"recommended", "1.23.1", &v70, "7.0.43-23"},
		{"recommended", "1.23.0", &v70, "7.0.37-20"},
		{"recommended", "1.22.0", &v70, "7.0.30-16"},
		{"recommended", "1.21.2", &v70, "7.0.28-15"},
		{"recommended", "1.21.1", &v70, "7.0.24-13"},
		{"recommended", "1.21.0", &v70, "7.0.24-13"},
		{"recommended", "1.20.1", &v70, "7.0.18-11"},
		{"recommended", "1.20.0", &v70, "7.0.18-11"},
		{"recommended", "1.19.0", &v70, "7.0.15-9"},
		{"recommended", "1.18.0", &v70, "7.0.14-8"},
		{"recommended", "1.17.0", &v70, "7.0.12-7"},
		{"recommended", "1.16.2", &v70, "7.0.8-5"},
		{"recommended", "1.16.1", &v70, "7.0.8-5"},
		{"recommended", "1.16.0", &v70, "7.0.8-5"},
		{"recommended", "1.23.1", &v60, "6.0.29-23"},
		{"recommended", "1.23.0", &v60, "6.0.29-23"},
		{"recommended", "1.22.0", &v60, "6.0.27-21"},
		{"recommended", "1.21.2", &v60, "6.0.27-21"},
		{"recommended", "1.21.1", &v60, "6.0.25-20"},
		{"recommended", "1.21.0", &v60, "6.0.25-20"},
		{"recommended", "1.20.1", &v60, "6.0.21-18"},
		{"recommended", "1.20.0", &v60, "6.0.21-18"},
		{"recommended", "1.19.1", &v60, "6.0.19-16"},
		{"recommended", "1.19.0", &v60, "6.0.19-16"},
		{"recommended", "1.18.0", &v60, "6.0.18-15"},
		{"recommended", "1.17.0", &v60, "6.0.16-13"},
		{"recommended", "1.16.2", &v60, "6.0.15-12"},
		{"recommended", "1.16.1", &v60, "6.0.15-12"},
		{"recommended", "1.16.0", &v60, "6.0.15-12"},
		{"recommended", "1.15.0", &v60, "6.0.9-7"},
		{"recommended", "1.18.0", &v50, "5.0.29-25"},
		{"recommended", "1.17.0", &v50, "5.0.28-24"},
		{"recommended", "1.16.2", &v50, "5.0.26-22"},
		{"recommended", "1.16.1", &v50, "5.0.26-22"},
		{"recommended", "1.16.0", &v50, "5.0.26-22"},
		{"recommended", "1.15.0", &v50, "5.0.20-17"},
		{"recommended", "1.14.0", &v50, "5.0.15-13"},
		{"recommended", "1.13.0", &v50, "5.0.11-10"},
		{"recommended", "1.12.0", &v50, "5.0.7-6"},
		{"recommended", "1.15.0", &v44, "4.4.24-23"},
		{"recommended", "1.14.0", &v44, "4.4.19-19"},
		{"recommended", "1.13.0", &v44, "4.4.16-16"},
		{"recommended", "1.12.0", &v44, "4.4.13-13"},
		{"recommended", "1.11.0", &v44, "4.4.10-11"},
		{"recommended", "1.10.0", &v44, "4.4.8-9"},
		{"recommended", "1.9.0", &v44, "4.4.6-8"},
		{"recommended", "1.8.0", &v44, "4.4.5-7"},
		{"recommended", "1.7.0", &v44, "4.4.3-5"},
		{"recommended", "1.6.0", &v44, "4.4.2-4"},
		{"recommended", "1.13.0", &v42, "4.2.22-22"},
		{"recommended", "1.12.0", &v42, "4.2.19-19"},
		{"recommended", "1.11.0", &v42, "4.2.17-17"},
		{"recommended", "1.10.0", &v42, "4.2.15-16"},
		{"recommended", "1.9.0", &v42, "4.2.14-15"},
		{"recommended", "1.8.0", &v42, "4.2.13-14"},
		{"recommended", "1.7.0", &v42, "4.2.12-13"},
		{"recommended", "1.6.0", &v42, "4.2.11-12"},
		{"recommended", "1.5.0", &v42, "4.2.8-8"},
		{"recommended", "1.11.0", &v40, "4.0.27-22"},
		{"recommended", "1.10.0", &v40, "4.0.26-21"},
		{"recommended", "1.9.0", &v40, "4.0.25-20"},
		{"recommended", "1.8.0", &v40, "4.0.23-18"},
		{"recommended", "1.7.0", &v40, "4.0.22-17"},
		{"recommended", "1.6.0", &v40, "4.0.21-15"},
		{"recommended", "1.5.0", &v40, "4.0.20-13"},
		{"recommended", "1.8.0", &v36, "3.6.23-13.0"},
		{"recommended", "1.7.0", &v36, "3.6.21-10.0"},
		{"recommended", "1.6.0", &v36, "3.6.21-10.0"},
		{"recommended", "1.5.0", &v36, "3.6.19-7.0"},

		// test exact
		{"8.3.17-5", "1.24.0", nil, "8.3.17-5"},
		{"8.0.38-16", "1.24.0", nil, "8.0.38-16"},
		{"8.0.32-14", "1.23.1", nil, "8.0.32-14"},
		{"8.0.26-11", "1.23.0", nil, "8.0.26-11"},
		{"8.0.19-7", "1.22.0", nil, "8.0.19-7"},
		{"8.0.17-6", "1.21.2", nil, "8.0.17-6"},
		{"8.0.12-4", "1.21.1", nil, "8.0.12-4"},
		{"8.0.12-4", "1.21.0", nil, "8.0.12-4"},
		{"8.0.8-3", "1.20.1", nil, "8.0.8-3"},
		{"8.0.8-3", "1.20.0", nil, "8.0.8-3"},
		{"8.0.4-1", "1.19.1", nil, "8.0.4-1"},
		{"8.0.4-1", "1.19.0", nil, "8.0.4-1"},
		{"7.0.48-25", "1.24.0", nil, "7.0.48-25"},
		{"7.0.43-23", "1.23.1", nil, "7.0.43-23"},
		{"7.0.37-20", "1.23.0", nil, "7.0.37-20"},
		{"7.0.30-16", "1.22.0", nil, "7.0.30-16"},
		{"7.0.28-15", "1.21.2", nil, "7.0.28-15"},
		{"7.0.24-13", "1.21.1", nil, "7.0.24-13"},
		{"7.0.24-13", "1.21.0", nil, "7.0.24-13"},
		{"7.0.18-11", "1.20.1", nil, "7.0.18-11"},
		{"7.0.18-11", "1.20.0", nil, "7.0.18-11"},
		{"7.0.15-9", "1.19.1", nil, "7.0.15-9"},
		{"7.0.15-9", "1.19.0", nil, "7.0.15-9"},
		{"7.0.14-8", "1.18.0", nil, "7.0.14-8"},
		{"7.0.12-7", "1.17.0", nil, "7.0.12-7"},
		{"7.0.8-5", "1.16.2", nil, "7.0.8-5"},
		{"7.0.8-5", "1.16.1", nil, "7.0.8-5"},
		{"7.0.8-5", "1.16.0", nil, "7.0.8-5"},
		{"6.0.29-23", "1.23.1", nil, "6.0.29-23"},
		{"6.0.29-23", "1.23.0", nil, "6.0.29-23"},
		{"6.0.27-21", "1.22.0", nil, "6.0.27-21"},
		{"6.0.27-21", "1.21.2", nil, "6.0.27-21"},
		{"6.0.25-20", "1.21.1", nil, "6.0.25-20"},
		{"6.0.25-20", "1.21.0", nil, "6.0.25-20"},
		{"6.0.21-18", "1.20.1", nil, "6.0.21-18"},
		{"6.0.21-18", "1.20.0", nil, "6.0.21-18"},
		{"6.0.19-16", "1.19.1", nil, "6.0.19-16"},
		{"6.0.19-16", "1.19.0", nil, "6.0.19-16"},
		{"6.0.18-15", "1.18.0", nil, "6.0.18-15"},
		{"6.0.16-13", "1.17.0", nil, "6.0.16-13"},
		{"6.0.15-12", "1.16.2", nil, "6.0.15-12"},
		{"6.0.15-12", "1.16.1", nil, "6.0.15-12"},
		{"6.0.15-12", "1.16.0", nil, "6.0.15-12"},
		{"6.0.5-4", "1.15.0", nil, "6.0.5-4"},
		{"6.0.4-3", "1.14.0", nil, "6.0.4-3"},
		{"5.0.29-25", "1.18.0", nil, "5.0.29-25"},
		{"5.0.28-24", "1.17.0", nil, "5.0.28-24"},
		{"5.0.26-22", "1.16.2", nil, "5.0.26-22"},
		{"5.0.26-22", "1.16.1", nil, "5.0.26-22"},
		{"5.0.26-22", "1.16.0", nil, "5.0.26-22"},
		{"5.0.14-12", "1.15.0", nil, "5.0.14-12"},
		{"5.0.14-12", "1.14.0", nil, "5.0.14-12"},
		{"5.0.7-6", "1.13.0", nil, "5.0.7-6"},
		{"5.0.2-1", "1.12.0", nil, "5.0.2-1"},
		{"5.0.2-1", "1.11.0", nil, "5.0.2-1"},
		{"5.0.2-1", "1.10.0", nil, "5.0.2-1"},
		{"4.4.18-18", "1.15.0", nil, "4.4.18-18"},
		{"4.4.18-18", "1.14.0", nil, "4.4.18-18"},
		{"4.4.13-13", "1.13.0", nil, "4.4.13-13"},
		{"4.4.6-8", "1.12.0", nil, "4.4.6-8"},
		{"4.4.6-8", "1.11.0", nil, "4.4.6-8"},
		{"4.4.6-8", "1.10.0", nil, "4.4.6-8"},
		{"4.4.2-4", "1.9.0", nil, "4.4.2-4"},
		{"4.4.2-4", "1.8.0", nil, "4.4.2-4"},
		{"4.4.2-4", "1.7.0", nil, "4.4.2-4"},
		{"4.4.2-4", "1.6.0", nil, "4.4.2-4"},
		{"4.2.22-22", "1.13.0", nil, "4.2.22-22"},
		{"4.2.14-15", "1.12.0", nil, "4.2.14-15"},
		{"4.2.14-15", "1.11.0", nil, "4.2.14-15"},
		{"4.2.14-15", "1.10.0", nil, "4.2.14-15"},
		{"4.2.7-7", "1.9.0", nil, "4.2.7-7"},
		{"4.2.7-7", "1.8.0", nil, "4.2.7-7"},
		{"4.2.7-7", "1.7.0", nil, "4.2.7-7"},
		{"4.2.7-7", "1.6.0", nil, "4.2.7-7"},
		{"4.2.7-7", "1.5.0", nil, "4.2.7-7"},
		{"4.0.25-20", "1.11.0", nil, "4.0.25-20"},
		{"4.0.25-20", "1.10.0", nil, "4.0.25-20"},
		{"4.0.18-11", "1.9.0", nil, "4.0.18-11"},
		{"4.0.18-11", "1.8.0", nil, "4.0.18-11"},
		{"4.0.18-11", "1.7.0", nil, "4.0.18-11"},
		{"4.0.18-11", "1.6.0", nil, "4.0.18-11"},
		{"4.0.18-11", "1.5.0", nil, "4.0.18-11"},
		{"3.6.18-5.0", "1.8.0", nil, "3.6.18-5.0"},
		{"3.6.18-5.0", "1.7.0", nil, "3.6.18-5.0"},
		{"3.6.18-5.0", "1.6.0", nil, "3.6.18-5.0"},
		{"3.6.18-5.0", "1.5.0", nil, "3.6.18-5.0"},

		//test with suffix
		{"8.3-latest", "1.24.0", nil, "8.3.17-5"},
		{"8.0-latest", "1.24.0", nil, "8.0.38-16"},
		{"8.0-latest", "1.23.1", nil, "8.0.32-14"},
		{"8.0-latest", "1.23.0", nil, "8.0.26-11"},
		{"8.0-latest", "1.22.0", nil, "8.0.19-7"},
		{"8.0-latest", "1.21.2", nil, "8.0.17-6"},
		{"8.0-latest", "1.21.1", nil, "8.0.12-4"},
		{"8.0-latest", "1.21.0", nil, "8.0.12-4"},
		{"8.0-latest", "1.20.1", nil, "8.0.8-3"},
		{"8.0-latest", "1.20.0", nil, "8.0.8-3"},
		{"8.0-latest", "1.19.1", nil, "8.0.4-1"},
		{"8.0-latest", "1.19.0", nil, "8.0.4-1"},
		{"7.0-latest", "1.24.0", nil, "7.0.48-25"},
		{"7.0-latest", "1.23.1", nil, "7.0.43-23"},
		{"7.0-latest", "1.23.0", nil, "7.0.37-20"},
		{"7.0-latest", "1.22.0", nil, "7.0.30-16"},
		{"7.0-latest", "1.21.2", nil, "7.0.28-15"},
		{"7.0-latest", "1.21.1", nil, "7.0.24-13"},
		{"7.0-latest", "1.21.0", nil, "7.0.24-13"},
		{"7.0-latest", "1.20.1", nil, "7.0.18-11"},
		{"7.0-latest", "1.20.0", nil, "7.0.18-11"},
		{"7.0-latest", "1.19.1", nil, "7.0.15-9"},
		{"7.0-latest", "1.19.0", nil, "7.0.15-9"},
		{"7.0-latest", "1.18.0", nil, "7.0.14-8"},
		{"7.0-latest", "1.17.0", nil, "7.0.12-7"},
		{"7.0-latest", "1.16.2", nil, "7.0.8-5"},
		{"7.0-latest", "1.16.1", nil, "7.0.8-5"},
		{"7.0-latest", "1.16.0", nil, "7.0.8-5"},
		{"6.0-latest", "1.23.1", nil, "6.0.29-23"},
		{"6.0-latest", "1.23.0", nil, "6.0.29-23"},
		{"6.0-latest", "1.22.0", nil, "6.0.27-21"},
		{"6.0-latest", "1.21.2", nil, "6.0.27-21"},
		{"6.0-latest", "1.21.1", nil, "6.0.25-20"},
		{"6.0-latest", "1.21.0", nil, "6.0.25-20"},
		{"6.0-latest", "1.20.1", nil, "6.0.21-18"},
		{"6.0-latest", "1.20.0", nil, "6.0.21-18"},
		{"6.0-latest", "1.19.1", nil, "6.0.19-16"},
		{"6.0-latest", "1.19.0", nil, "6.0.19-16"},
		{"6.0-latest", "1.18.0", nil, "6.0.18-15"},
		{"6.0-latest", "1.17.0", nil, "6.0.16-13"},
		{"6.0-latest", "1.16.2", nil, "6.0.15-12"},
		{"6.0-latest", "1.16.1", nil, "6.0.15-12"},
		{"6.0-latest", "1.16.0", nil, "6.0.15-12"},
		{"6.0-latest", "1.15.0", nil, "6.0.9-7"},
		{"6.0-latest", "1.14.0", nil, "6.0.5-4"},
		{"5.0-latest", "1.15.0", nil, "5.0.20-17"},
		{"5.0-latest", "1.14.0", nil, "5.0.15-13"},
		{"5.0-latest", "1.13.0", nil, "5.0.11-10"},
		{"5.0-latest", "1.12.0", nil, "5.0.7-6"},
		{"5.0-latest", "1.11.0", nil, "5.0.4-3"},
		{"5.0-latest", "1.10.0", nil, "5.0.2-1"},
		{"5.0-latest", "1.18.0", nil, "5.0.29-25"},
		{"5.0-latest", "1.17.0", nil, "5.0.28-24"},
		{"5.0-latest", "1.16.2", nil, "5.0.26-22"},
		{"5.0-latest", "1.16.1", nil, "5.0.26-22"},
		{"5.0-latest", "1.16.0", nil, "5.0.26-22"},
		{"4.4-latest", "1.15.0", nil, "4.4.24-23"},
		{"4.4-latest", "1.14.0", nil, "4.4.19-19"},
		{"4.4-latest", "1.13.0", nil, "4.4.16-16"},
		{"4.4-latest", "1.12.0", nil, "4.4.13-13"},
		{"4.4-latest", "1.11.0", nil, "4.4.10-11"},
		{"4.4-latest", "1.10.0", nil, "4.4.8-9"},
		{"4.4-latest", "1.9.0", nil, "4.4.6-8"},
		{"4.4-latest", "1.8.0", nil, "4.4.5-7"},
		{"4.4-latest", "1.7.0", nil, "4.4.3-5"},
		{"4.4-latest", "1.6.0", nil, "4.4.2-4"},
		{"4.2-latest", "1.13.0", nil, "4.2.22-22"},
		{"4.2-latest", "1.12.0", nil, "4.2.19-19"},
		{"4.2-latest", "1.11.0", nil, "4.2.17-17"},
		{"4.2-latest", "1.10.0", nil, "4.2.15-16"},
		{"4.2-latest", "1.9.0", nil, "4.2.14-15"},
		{"4.2-latest", "1.8.0", nil, "4.2.13-14"},
		{"4.2-latest", "1.7.0", nil, "4.2.12-13"},
		{"4.2-latest", "1.6.0", nil, "4.2.11-12"},
		{"4.2-latest", "1.5.0", nil, "4.2.8-8"},
		{"4.0-latest", "1.11.0", nil, "4.0.27-22"},
		{"4.0-latest", "1.10.0", nil, "4.0.26-21"},
		{"4.0-latest", "1.9.0", nil, "4.0.25-20"},
		{"4.0-latest", "1.8.0", nil, "4.0.23-18"},
		{"4.0-latest", "1.7.0", nil, "4.0.22-17"},
		{"4.0-latest", "1.6.0", nil, "4.0.21-15"},
		{"4.0-latest", "1.5.0", nil, "4.0.20-13"},
		{"3.6-latest", "1.8.0", nil, "3.6.23-13.0"},
		{"3.6-latest", "1.7.0", nil, "3.6.21-10.0"},
		{"3.6-latest", "1.6.0", nil, "3.6.21-10.0"},
		{"3.6-latest", "1.5.0", nil, "3.6.19-7.0"},

		{"8.3-recommended", "1.24.0", nil, "8.3.17-5"},
		{"8.0-recommended", "1.24.0", nil, "8.0.38-16"},
		{"8.0-recommended", "1.23.1", nil, "8.0.32-14"},
		{"8.0-recommended", "1.23.0", nil, "8.0.26-11"},
		{"8.0-recommended", "1.22.0", nil, "8.0.19-7"},
		{"8.0-recommended", "1.21.2", nil, "8.0.17-6"},
		{"8.0-recommended", "1.21.1", nil, "8.0.12-4"},
		{"8.0-recommended", "1.21.0", nil, "8.0.12-4"},
		{"7.0-recommended", "1.24.0", nil, "7.0.48-25"},
		{"7.0-recommended", "1.23.1", nil, "7.0.43-23"},
		{"7.0-recommended", "1.23.0", nil, "7.0.37-20"},
		{"7.0-recommended", "1.22.0", nil, "7.0.30-16"},
		{"7.0-recommended", "1.21.2", nil, "7.0.28-15"},
		{"7.0-recommended", "1.21.1", nil, "7.0.24-13"},
		{"7.0-recommended", "1.21.0", nil, "7.0.24-13"},
		{"7.0-recommended", "1.20.1", nil, "7.0.18-11"},
		{"7.0-recommended", "1.20.0", nil, "7.0.18-11"},
		{"7.0-recommended", "1.19.1", nil, "7.0.15-9"},
		{"7.0-recommended", "1.19.0", nil, "7.0.15-9"},
		{"7.0-recommended", "1.18.0", nil, "7.0.14-8"},
		{"7.0-recommended", "1.17.0", nil, "7.0.12-7"},
		{"7.0-recommended", "1.16.2", nil, "7.0.8-5"},
		{"7.0-recommended", "1.16.1", nil, "7.0.8-5"},
		{"7.0-recommended", "1.16.0", nil, "7.0.8-5"},
		{"6.0-recommended", "1.23.1", nil, "6.0.29-23"},
		{"6.0-recommended", "1.23.0", nil, "6.0.29-23"},
		{"6.0-recommended", "1.22.0", nil, "6.0.27-21"},
		{"6.0-recommended", "1.21.2", nil, "6.0.27-21"},
		{"6.0-recommended", "1.21.1", nil, "6.0.25-20"},
		{"6.0-recommended", "1.21.0", nil, "6.0.25-20"},
		{"6.0-recommended", "1.20.1", nil, "6.0.21-18"},
		{"6.0-recommended", "1.20.0", nil, "6.0.21-18"},
		{"6.0-recommended", "1.19.1", nil, "6.0.19-16"},
		{"6.0-recommended", "1.19.0", nil, "6.0.19-16"},
		{"6.0-recommended", "1.18.0", nil, "6.0.18-15"},
		{"6.0-recommended", "1.17.0", nil, "6.0.16-13"},
		{"6.0-recommended", "1.16.2", nil, "6.0.15-12"},
		{"6.0-recommended", "1.16.1", nil, "6.0.15-12"},
		{"6.0-recommended", "1.16.0", nil, "6.0.15-12"},
		{"6.0-recommended", "1.15.0", nil, "6.0.9-7"},
		{"6.0-recommended", "1.14.0", nil, "6.0.5-4"},
		{"5.0-recommended", "1.18.0", nil, "5.0.29-25"},
		{"5.0-recommended", "1.17.0", nil, "5.0.28-24"},
		{"5.0-recommended", "1.16.2", nil, "5.0.26-22"},
		{"5.0-recommended", "1.16.1", nil, "5.0.26-22"},
		{"5.0-recommended", "1.16.0", nil, "5.0.26-22"},
		{"5.0-recommended", "1.15.0", nil, "5.0.20-17"},
		{"5.0-recommended", "1.14.0", nil, "5.0.15-13"},
		{"5.0-recommended", "1.13.0", nil, "5.0.11-10"},
		{"5.0-recommended", "1.12.0", nil, "5.0.7-6"},
		{"4.4-recommended", "1.14.0", nil, "4.4.19-19"},
		{"4.4-recommended", "1.13.0", nil, "4.4.16-16"},
		{"4.4-recommended", "1.12.0", nil, "4.4.13-13"},
		{"4.4-recommended", "1.11.0", nil, "4.4.10-11"},
		{"4.4-recommended", "1.10.0", nil, "4.4.8-9"},
		{"4.4-recommended", "1.9.0", nil, "4.4.6-8"},
		{"4.4-recommended", "1.8.0", nil, "4.4.5-7"},
		{"4.4-recommended", "1.7.0", nil, "4.4.3-5"},
		{"4.4-recommended", "1.6.0", nil, "4.4.2-4"},
		{"4.2-recommended", "1.13.0", nil, "4.2.22-22"},
		{"4.2-recommended", "1.12.0", nil, "4.2.19-19"},
		{"4.2-recommended", "1.11.0", nil, "4.2.17-17"},
		{"4.2-recommended", "1.10.0", nil, "4.2.15-16"},
		{"4.2-recommended", "1.9.0", nil, "4.2.14-15"},
		{"4.2-recommended", "1.8.0", nil, "4.2.13-14"},
		{"4.2-recommended", "1.7.0", nil, "4.2.12-13"},
		{"4.2-recommended", "1.6.0", nil, "4.2.11-12"},
		{"4.2-recommended", "1.5.0", nil, "4.2.8-8"},
		{"4.0-recommended", "1.11.0", nil, "4.0.27-22"},
		{"4.0-recommended", "1.10.0", nil, "4.0.26-21"},
		{"4.0-recommended", "1.9.0", nil, "4.0.25-20"},
		{"4.0-recommended", "1.8.0", nil, "4.0.23-18"},
		{"4.0-recommended", "1.7.0", nil, "4.0.22-17"},
		{"4.0-recommended", "1.6.0", nil, "4.0.21-15"},
		{"4.0-recommended", "1.5.0", nil, "4.0.20-13"},
		{"3.6-recommended", "1.8.0", nil, "3.6.23-13.0"},
		{"3.6-recommended", "1.7.0", nil, "3.6.21-10.0"},
		{"3.6-recommended", "1.6.0", nil, "3.6.21-10.0"},
		{"3.6-recommended", "1.5.0", nil, "3.6.19-7.0"},
	}

	for _, c := range cases {
		params := &version_service.VersionServiceApplyParams{
			Apply:           c.apply,
			OperatorVersion: c.operator,
			Product:         "psmdb-operator",
		}
		params.WithTimeout(2 * time.Second)
		if c.dbVersion != nil {
			params.DatabaseVersion = c.dbVersion
		}

		resp, err := cli.VersionService.VersionServiceApply(params)
		assert.NoError(t, err)

		v := getVersion(resp.Payload.Versions[0].Matrix.Mongod)
		assert.Equal(t, c.version, v)
	}
}

func TestApplyPGReturnedVersions(t *testing.T) {
	cli := cli()

	cases := []struct {
		apply     string
		operator  string
		dbVersion string
		version   string
	}{
		// test latest
		{"latest", "3.1.2", "", "19.0.1-4"},
		{"latest", "3.1.2", "19.0.1-4", "19.0.1-4"},
		{"latest", "3.1.2", "19.0.1", "19.0.1-4"},
		{"latest", "3.1.2", "18.7.1-4", "18.7.1-4"},
		{"latest", "3.1.2", "18.7.1", "18.7.1-4"},
		{"latest", "3.1.2", "18.6.1-3", "18.7.1-4"},
		{"latest", "3.1.2", "18.7.1-2", "18.7.1-4"},
		{"latest", "3.1.2", "17.12.1-4", "17.12.1-4"},
		{"latest", "3.1.2", "17.12.1", "17.12.1-4"},
		{"latest", "3.1.2", "17.11.1-3", "17.12.1-4"},
		{"latest", "3.1.2", "17.12.1-2", "17.12.1-4"},
		{"latest", "3.1.2", "16.16-4", "16.16-4"},
		{"latest", "3.1.2", "16.16", "16.16-4"},
		{"latest", "3.1.2", "16.15-3", "16.16-4"},
		{"latest", "3.1.2", "16.16-2", "16.16-4"},
		{"latest", "3.1.2", "15.20-4", "15.20-4"},
		{"latest", "3.1.2", "15.20", "15.20-4"},
		{"latest", "3.1.2", "15.19-3", "15.20-4"},
		{"latest", "3.1.2", "15.20-2", "15.20-4"},
		{"latest", "3.1.2", "14.25-4", "14.25-4"},
		{"latest", "3.1.2", "14.25", "14.25-4"},
		{"latest", "3.1.2", "14.24-3", "14.25-4"},
		{"latest", "3.1.2", "14.25-2", "14.25-4"},
		{"latest", "3.1.1", "", "19.0.1-2"},
		{"latest", "3.1.1", "19.0.1-2", "19.0.1-2"},
		{"latest", "3.1.1", "19.0.1", "19.0.1-2"},
		{"latest", "3.1.1", "18.7.1-2", "18.7.1-2"},
		{"latest", "3.1.1", "18.7.1", "18.7.1-2"},
		{"latest", "3.1.1", "18.6.1-3", "18.7.1-2"},
		{"latest", "3.1.1", "17.12.1-2", "17.12.1-2"},
		{"latest", "3.1.1", "17.12.1", "17.12.1-2"},
		{"latest", "3.1.1", "17.11.1-3", "17.12.1-2"},
		{"latest", "3.1.1", "16.16-2", "16.16-2"},
		{"latest", "3.1.1", "16.16", "16.16-2"},
		{"latest", "3.1.1", "16.15-3", "16.16-2"},
		{"latest", "3.1.1", "15.20-2", "15.20-2"},
		{"latest", "3.1.1", "15.20", "15.20-2"},
		{"latest", "3.1.1", "15.19-3", "15.20-2"},
		{"latest", "3.1.1", "14.25-2", "14.25-2"},
		{"latest", "3.1.1", "14.25", "14.25-2"},
		{"latest", "3.1.1", "14.24-3", "14.25-2"},
		{"latest", "3.1.0", "", "18.6.1-3"},
		{"latest", "3.1.0", "18.6.1-3", "18.6.1-3"},
		{"latest", "3.1.0", "17.11.1-3", "17.11.1-3"},
		{"latest", "3.1.0", "17.11.1", "17.11.1-3"},
		{"latest", "3.1.0", "16.15-3", "16.15-3"},
		{"latest", "3.1.0", "16.15", "16.15-3"},
		{"latest", "3.1.0", "15.19-3", "15.19-3"},
		{"latest", "3.1.0", "15.19", "15.19-3"},
		{"latest", "3.1.0", "14.24-3", "14.24-3"},
		{"latest", "3.1.0", "14.24", "14.24-3"},
		{"latest", "3.0.0", "", "18.4"},
		{"latest", "3.0.0", "17.10", "17.10"},
		{"latest", "3.0.0", "16.14", "16.14"},
		{"latest", "3.0.0", "15.18", "15.18"},
		{"latest", "3.0.0", "14.23", "14.23"},
		{"latest", "2.9.0", "", "18.3"},
		{"latest", "2.9.0", "17.9", "17.9"},
		{"latest", "2.9.0", "16.13", "16.13"},
		{"latest", "2.9.0", "15.17", "15.17"},
		{"latest", "2.9.0", "14.22", "14.22"},
		{"latest", "2.8.2", "", "18.1"},
		{"latest", "2.8.2", "17.7", "17.7"},
		{"latest", "2.8.2", "16.11", "16.11"},
		{"latest", "2.8.2", "15.15", "15.15"},
		{"latest", "2.8.2", "14.20", "14.20"},
		{"latest", "2.8.2", "13.23", "13.23"},
		{"latest", "2.8.1", "", "18.1"},
		{"latest", "2.8.1", "17.7", "17.7"},
		{"latest", "2.8.1", "16.11", "16.11"},
		{"latest", "2.8.1", "15.15", "15.15"},
		{"latest", "2.8.1", "14.20", "14.20"},
		{"latest", "2.8.1", "13.23", "13.23"},
		{"latest", "2.8.0", "", "17.6"},
		{"latest", "2.8.0", "16.10", "16.10"},
		{"latest", "2.8.0", "15.14", "15.14"},
		{"latest", "2.8.0", "14.19", "14.19"},
		{"latest", "2.8.0", "13.22", "13.22"},
		{"latest", "2.7.0", "", "17.5.2"},
		{"latest", "2.7.0", "16.9", "16.9"},
		{"latest", "2.7.0", "15.13", "15.13"},
		{"latest", "2.7.0", "14.18", "14.18"},
		{"latest", "2.7.0", "13.21", "13.21"},
		{"latest", "2.6.0", "", "17.4"},
		{"latest", "2.6.0", "16.8", "16.8"},
		{"latest", "2.6.0", "15.12", "15.12"},
		{"latest", "2.6.0", "14.17", "14.17"},
		{"latest", "2.6.0", "13.20", "13.20"},
		{"latest", "2.5.1", "", "16.8"},
		{"latest", "2.5.1", "15.12", "15.12"},
		{"latest", "2.5.1", "14.17", "14.17"},
		{"latest", "2.5.1", "13.20", "13.20"},
		{"latest", "2.5.1", "12.20", "12.20"},
		{"latest", "2.5.0", "", "16.4"},
		{"latest", "2.5.0", "15.8", "15.8"},
		{"latest", "2.5.0", "14.13", "14.13"},
		{"latest", "2.5.0", "13.16", "13.16"},
		{"latest", "2.5.0", "12.20", "12.20"},
		{"latest", "2.4.1", "", "16.3"},
		{"latest", "2.4.1", "15.7", "15.7"},
		{"latest", "2.4.1", "14.12", "14.12"},
		{"latest", "2.4.1", "13.15", "13.15"},
		{"latest", "2.4.1", "12.19", "12.19"},
		{"latest", "2.4.0", "", "16.3"},
		{"latest", "2.4.0", "15.7", "15.7"},
		{"latest", "2.4.0", "14.12", "14.12"},
		{"latest", "2.4.0", "13.15", "13.15"},
		{"latest", "2.4.0", "12.19", "12.19"},
		{"latest", "2.3.1", "", "16.1"},
		{"latest", "2.3.1", "15.5", "15.5"},
		{"latest", "2.3.1", "14.10", "14.10"},
		{"latest", "2.3.1", "13.13", "13.13"},
		{"latest", "2.3.1", "12.17", "12.17"},
		{"latest", "2.3.0", "", "16.1"},
		{"latest", "2.3.0", "15.5", "15.5"},
		{"latest", "2.3.0", "14.10", "14.10"},
		{"latest", "2.3.0", "13.13", "13.13"},
		{"latest", "2.3.0", "12.17", "12.17"},
		{"latest", "2.2.0", "", "15.2"},
		{"latest", "2.2.0", "14.7", "14.7"},
		{"latest", "2.2.0", "13.10", "13.10"},
		{"latest", "2.2.0", "12.14", "12.14"},

		// test recommended
		{"recommended", "3.1.2", "19.0.1", "19.0.1-4"},
		{"recommended", "3.1.2", "19.0", "19.0.1-4"},
		{"recommended", "3.1.2", "", "18.7.1-4"},
		{"recommended", "3.1.2", "18.7.1-4", "18.7.1-4"},
		{"recommended", "3.1.2", "18.7.1", "18.7.1-4"},
		{"recommended", "3.1.2", "18.6.1-3", "18.7.1-4"},
		{"recommended", "3.1.2", "18.7.1-2", "18.7.1-4"},
		{"recommended", "3.1.2", "18.6", "18.7.1-4"},
		{"recommended", "3.1.2", "17.12.1-4", "17.12.1-4"},
		{"recommended", "3.1.2", "17.12.1", "17.12.1-4"},
		{"recommended", "3.1.2", "17.11.1-3", "17.12.1-4"},
		{"recommended", "3.1.2", "17.12.1-2", "17.12.1-4"},
		{"recommended", "3.1.2", "17.11", "17.12.1-4"},
		{"recommended", "3.1.2", "16.16-4", "16.16-4"},
		{"recommended", "3.1.2", "16.16", "16.16-4"},
		{"recommended", "3.1.2", "16.15-3", "16.16-4"},
		{"recommended", "3.1.2", "16.16-2", "16.16-4"},
		{"recommended", "3.1.2", "15.20-4", "15.20-4"},
		{"recommended", "3.1.2", "15.20", "15.20-4"},
		{"recommended", "3.1.2", "15.19-3", "15.20-4"},
		{"recommended", "3.1.2", "15.20-2", "15.20-4"},
		{"recommended", "3.1.2", "14.25-4", "14.25-4"},
		{"recommended", "3.1.2", "14.25", "14.25-4"},
		{"recommended", "3.1.2", "14.24-3", "14.25-4"},
		{"recommended", "3.1.2", "14.25-2", "14.25-4"},
		{"recommended", "3.1.1", "19.0.1", "19.0.1-2"},
		{"recommended", "3.1.1", "19.0", "19.0.1-2"},
		{"recommended", "3.1.1", "", "18.7.1-2"},
		{"recommended", "3.1.1", "18.7.1-2", "18.7.1-2"},
		{"recommended", "3.1.1", "18.7.1", "18.7.1-2"},
		{"recommended", "3.1.1", "18.6.1-3", "18.7.1-2"},
		{"recommended", "3.1.1", "18.6", "18.7.1-2"},
		{"recommended", "3.1.1", "17.12.1-2", "17.12.1-2"},
		{"recommended", "3.1.1", "17.12.1", "17.12.1-2"},
		{"recommended", "3.1.1", "17.11.1-3", "17.12.1-2"},
		{"recommended", "3.1.1", "17.11", "17.12.1-2"},
		{"recommended", "3.1.1", "16.16-2", "16.16-2"},
		{"recommended", "3.1.1", "16.16", "16.16-2"},
		{"recommended", "3.1.1", "16.15-3", "16.16-2"},
		{"recommended", "3.1.1", "15.20-2", "15.20-2"},
		{"recommended", "3.1.1", "15.20", "15.20-2"},
		{"recommended", "3.1.1", "15.19-3", "15.20-2"},
		{"recommended", "3.1.1", "14.25-2", "14.25-2"},
		{"recommended", "3.1.1", "14.25", "14.25-2"},
		{"recommended", "3.1.1", "14.24-3", "14.25-2"},
		{"recommended", "3.1.0", "", "18.6.1-3"},
		{"recommended", "3.1.0", "18.6.1-3", "18.6.1-3"},
		{"recommended", "3.1.0", "17.11.1-3", "17.11.1-3"},
		{"recommended", "3.1.0", "17.11.1", "17.11.1-3"},
		{"recommended", "3.1.0", "16.15-3", "16.15-3"},
		{"recommended", "3.1.0", "16.15", "16.15-3"},
		{"recommended", "3.1.0", "15.19-3", "15.19-3"},
		{"recommended", "3.1.0", "15.19", "15.19-3"},
		{"recommended", "3.1.0", "14.24-3", "14.24-3"},
		{"recommended", "3.1.0", "14.24", "14.24-3"},
		{"recommended", "3.0.0", "", "18.4"},
		{"recommended", "3.0.0", "17.10", "17.10"},
		{"recommended", "3.0.0", "16.14", "16.14"},
		{"recommended", "3.0.0", "15.18", "15.18"},
		{"recommended", "3.0.0", "14.23", "14.23"},
		{"recommended", "2.9.0", "", "18.3"},
		{"recommended", "2.9.0", "17.9", "17.9"},
		{"recommended", "2.9.0", "16.13", "16.13"},
		{"recommended", "2.9.0", "15.17", "15.17"},
		{"recommended", "2.9.0", "14.22", "14.22"},
		{"recommended", "2.8.2", "", "17.7"},
		{"recommended", "2.8.2", "16.11", "16.11"},
		{"recommended", "2.8.2", "15.15", "15.15"},
		{"recommended", "2.8.2", "14.20", "14.20"},
		{"recommended", "2.8.2", "13.23", "13.23"},
		{"recommended", "2.8.1", "", "17.7"},
		{"recommended", "2.8.1", "16.11", "16.11"},
		{"recommended", "2.8.1", "15.15", "15.15"},
		{"recommended", "2.8.1", "14.20", "14.20"},
		{"recommended", "2.8.1", "13.23", "13.23"},
		{"recommended", "2.8.0", "", "17.6"},
		{"recommended", "2.8.0", "16.10", "16.10"},
		{"recommended", "2.8.0", "15.14", "15.14"},
		{"recommended", "2.8.0", "14.19", "14.19"},
		{"recommended", "2.8.0", "13.22", "13.22"},
		{"recommended", "2.7.0", "", "17.5.2"},
		{"recommended", "2.7.0", "16.9", "16.9"},
		{"recommended", "2.7.0", "15.13", "15.13"},
		{"recommended", "2.7.0", "14.18", "14.18"},
		{"recommended", "2.7.0", "13.21", "13.21"},
		{"recommended", "2.6.0", "", "17.4"},
		{"recommended", "2.6.0", "16.8", "16.8"},
		{"recommended", "2.6.0", "15.12", "15.12"},
		{"recommended", "2.6.0", "14.17", "14.17"},
		{"recommended", "2.6.0", "13.20", "13.20"},
		{"recommended", "2.5.1", "", "16.8"},
		{"recommended", "2.5.1", "15.12", "15.12"},
		{"recommended", "2.5.1", "14.17", "14.17"},
		{"recommended", "2.5.1", "13.20", "13.20"},
		{"recommended", "2.5.0", "", "16.4"},
		{"recommended", "2.5.0", "15.8", "15.8"},
		{"recommended", "2.5.0", "14.13", "14.13"},
		{"recommended", "2.5.0", "13.16", "13.16"},
		{"recommended", "2.5.0", "12.20", "12.20"},
		{"recommended", "2.4.1", "", "16.3"},
		{"recommended", "2.4.1", "15.7", "15.7"},
		{"recommended", "2.4.1", "14.12", "14.12"},
		{"recommended", "2.4.1", "13.15", "13.15"},
		{"recommended", "2.4.1", "12.19", "12.19"},
		{"recommended", "2.4.0", "", "16.3"},
		{"recommended", "2.4.0", "15.7", "15.7"},
		{"recommended", "2.4.0", "14.12", "14.12"},
		{"recommended", "2.4.0", "13.15", "13.15"},
		{"recommended", "2.4.0", "12.19", "12.19"},
		{"recommended", "2.3.1", "", "16.1"},
		{"recommended", "2.3.1", "15.5", "15.5"},
		{"recommended", "2.3.1", "14.10", "14.10"},
		{"recommended", "2.3.1", "13.13", "13.13"},
		{"recommended", "2.3.1", "12.17", "12.17"},
		{"recommended", "2.3.0", "", "16.1"},
		{"recommended", "2.3.0", "15.5", "15.5"},
		{"recommended", "2.3.0", "14.10", "14.10"},
		{"recommended", "2.3.0", "13.13", "13.13"},
		{"recommended", "2.3.0", "12.17", "12.17"},
		{"recommended", "2.2.0", "", "15.2"},
		{"recommended", "2.2.0", "14.7", "14.7"},
		{"recommended", "2.2.0", "13.10", "13.10"},
		{"recommended", "2.2.0", "12.14", "12.14"},

		// test exact
		{"19.0.1-4", "3.1.2", "", "19.0.1-4"},
		{"18.7.1-4", "3.1.2", "", "18.7.1-4"},
		{"17.12.1-4", "3.1.2", "", "17.12.1-4"},
		{"16.16-4", "3.1.2", "", "16.16-4"},
		{"15.20-4", "3.1.2", "", "15.20-4"},
		{"14.25-4", "3.1.2", "", "14.25-4"},
		{"18.6.1-3", "3.1.2", "", "18.6.1-3"},
		{"18.7.1-2", "3.1.2", "", "18.7.1-2"},
		{"18.6.1", "3.1.2", "", "18.6.1"},
		{"17.11.1-3", "3.1.2", "", "17.11.1-3"},
		{"17.12.1-2", "3.1.2", "", "17.12.1-2"},
		{"16.15-3", "3.1.2", "", "16.15-3"},
		{"16.16-2", "3.1.2", "", "16.16-2"},
		{"15.19-3", "3.1.2", "", "15.19-3"},
		{"15.20-2", "3.1.2", "", "15.20-2"},
		{"14.24-3", "3.1.2", "", "14.24-3"},
		{"14.25-2", "3.1.2", "", "14.25-2"},
		{"19.0.1-2", "3.1.1", "", "19.0.1-2"},
		{"18.7.1-2", "3.1.1", "", "18.7.1-2"},
		{"17.12.1-2", "3.1.1", "", "17.12.1-2"},
		{"16.16-2", "3.1.1", "", "16.16-2"},
		{"15.20-2", "3.1.1", "", "15.20-2"},
		{"14.25-2", "3.1.1", "", "14.25-2"},
		{"19.0.1", "3.1.1", "", "19.0.1-2"},
		{"18.7.1", "3.1.1", "", "18.7.1-2"},
		{"17.12.1", "3.1.1", "", "17.12.1-2"},
		{"16.16", "3.1.1", "", "16.16-2"},
		{"15.20", "3.1.1", "", "15.20-2"},
		{"14.25", "3.1.1", "", "14.25-2"},
		{"18.6.1-3", "3.1.1", "", "18.6.1-3"},
		{"18.6.1", "3.1.1", "", "18.6.1"},
		{"17.11.1-3", "3.1.1", "", "17.11.1-3"},
		{"16.15-3", "3.1.1", "", "16.15-3"},
		{"15.19-3", "3.1.1", "", "15.19-3"},
		{"14.24-3", "3.1.1", "", "14.24-3"},
		{"18.6.1-3", "3.1.0", "", "18.6.1-3"},
		{"17.11.1-3", "3.1.0", "", "17.11.1-3"},
		{"16.15-3", "3.1.0", "", "16.15-3"},
		{"15.19-3", "3.1.0", "", "15.19-3"},
		{"14.24-3", "3.1.0", "", "14.24-3"},
		{"18.6.1", "3.1.0", "", "18.6.1"},
		{"17.11.1", "3.1.0", "", "17.11.1"},
		{"16.15", "3.1.0", "", "16.15"},
		{"15.19", "3.1.0", "", "15.19"},
		{"14.24", "3.1.0", "", "14.24"},
		{"18.4", "3.0.0", "", "18.4"},
		{"17.10", "3.0.0", "", "17.10"},
		{"16.14", "3.0.0", "", "16.14"},
		{"15.18", "3.0.0", "", "15.18"},
		{"14.23", "3.0.0", "", "14.23"},
		{"18.3", "2.9.0", "", "18.3"},
		{"17.9", "2.9.0", "", "17.9"},
		{"16.13", "2.9.0", "", "16.13"},
		{"15.17", "2.9.0", "", "15.17"},
		{"14.22", "2.9.0", "", "14.22"},
		{"18.1", "2.8.2", "", "18.1"},
		{"17.7", "2.8.2", "", "17.7"},
		{"16.11", "2.8.2", "", "16.11"},
		{"15.15", "2.8.2", "", "15.15"},
		{"14.20", "2.8.2", "", "14.20"},
		{"13.23", "2.8.2", "", "13.23"},
		{"18.1", "2.8.1", "", "18.1"},
		{"17.7", "2.8.1", "", "17.7"},
		{"16.11", "2.8.1", "", "16.11"},
		{"15.15", "2.8.1", "", "15.15"},
		{"14.20", "2.8.1", "", "14.20"},
		{"13.23", "2.8.1", "", "13.23"},
		{"17.6", "2.8.0", "", "17.6"},
		{"16.10", "2.8.0", "", "16.10"},
		{"15.14", "2.8.0", "", "15.14"},
		{"14.19", "2.8.0", "", "14.19"},
		{"13.22", "2.8.0", "", "13.22"},
		{"17.5.2", "2.7.0", "", "17.5.2"},
		{"16.9", "2.7.0", "", "16.9"},
		{"15.13", "2.7.0", "", "15.13"},
		{"14.18", "2.7.0", "", "14.18"},
		{"13.21", "2.7.0", "", "13.21"},
		{"17.4", "2.6.0", "", "17.4"},
		{"16.8", "2.6.0", "", "16.8"},
		{"15.12", "2.6.0", "", "15.12"},
		{"14.17", "2.6.0", "", "14.17"},
		{"13.20", "2.6.0", "", "13.20"},
		{"16.8", "2.5.1", "", "16.8"},
		{"15.12", "2.5.1", "", "15.12"},
		{"14.17", "2.5.1", "", "14.17"},
		{"13.20", "2.5.1", "", "13.20"},
		{"12.20", "2.5.1", "", "12.20"},
		{"16.4", "2.5.0", "", "16.4"},
		{"15.8", "2.5.0", "", "15.8"},
		{"14.13", "2.5.0", "", "14.13"},
		{"13.16", "2.5.0", "", "13.16"},
		{"12.20", "2.5.0", "", "12.20"},
		{"16.3", "2.4.1", "", "16.3"},
		{"15.7", "2.4.1", "", "15.7"},
		{"14.12", "2.4.1", "", "14.12"},
		{"13.15", "2.4.1", "", "13.15"},
		{"12.19", "2.4.1", "", "12.19"},
		{"16.3", "2.4.0", "", "16.3"},
		{"15.7", "2.4.0", "", "15.7"},
		{"14.12", "2.4.0", "", "14.12"},
		{"13.15", "2.4.0", "", "13.15"},
		{"12.19", "2.4.0", "", "12.19"},
		{"16.1", "2.3.1", "", "16.1"},
		{"15.5", "2.3.1", "", "15.5"},
		{"14.10", "2.3.1", "", "14.10"},
		{"13.13", "2.3.1", "", "13.13"},
		{"12.17", "2.3.1", "", "12.17"},
		{"16.1", "2.3.0", "", "16.1"},
		{"15.5", "2.3.0", "", "15.5"},
		{"14.10", "2.3.0", "", "14.10"},
		{"13.13", "2.3.0", "", "13.13"},
		{"12.17", "2.3.0", "", "12.17"},
		{"15.2", "2.2.0", "", "15.2"},
		{"14.7", "2.2.0", "", "14.7"},
		{"13.10", "2.2.0", "", "13.10"},
		{"12.14", "2.2.0", "", "12.14"},
		{"12.8", "1.1.0", "", "12.8"},
		{"13.5", "1.1.0", "", "13.5"},
		{"14.1", "1.1.0", "", "14.1"},
		{"12.11", "1.3.0", "", "12.11"},
		{"13.7", "1.3.0", "", "13.7"},
		{"14.4", "1.3.0", "", "14.4"},
		{"12.14", "1.4.0", "", "12.14"},
		{"13.10", "1.4.0", "", "13.10"},
		{"14.7", "1.4.0", "", "14.7"},
		{"12.16", "1.5.0", "", "12.16"},
		{"13.12", "1.5.0", "", "13.12"},
		{"14.9", "1.5.0", "", "14.9"},
		{"12.16", "1.5.1", "", "12.16"},
		{"13.12", "1.5.1", "", "13.12"},
		{"14.9", "1.5.1", "", "14.9"},
		{"12.18", "1.6.0", "", "12.18"},
		{"13.14", "1.6.0", "", "13.14"},
		{"14.11", "1.6.0", "", "14.11"},

		//test with suffix
		{"14-latest", "3.1.2", "", "14.25-4"},
		{"15-latest", "3.1.2", "", "15.20-4"},
		{"16-latest", "3.1.2", "", "16.16-4"},
		{"17-latest", "3.1.2", "", "17.12.1-4"},
		{"18-latest", "3.1.2", "", "18.7.1-4"},
		{"19-latest", "3.1.2", "", "19.0.1-4"},
		{"14-latest", "3.1.1", "", "14.25-2"},
		{"15-latest", "3.1.1", "", "15.20-2"},
		{"16-latest", "3.1.1", "", "16.16-2"},
		{"17-latest", "3.1.1", "", "17.12.1-2"},
		{"18-latest", "3.1.1", "", "18.7.1-2"},
		{"19-latest", "3.1.1", "", "19.0.1-2"},
		{"14-latest", "3.1.0", "", "14.24-3"},
		{"15-latest", "3.1.0", "", "15.19-3"},
		{"16-latest", "3.1.0", "", "16.15-3"},
		{"17-latest", "3.1.0", "", "17.11.1-3"},
		{"18-latest", "3.1.0", "", "18.6.1-3"},
		{"14-latest", "3.0.0", "", "14.23"},
		{"15-latest", "3.0.0", "", "15.18"},
		{"16-latest", "3.0.0", "", "16.14"},
		{"17-latest", "3.0.0", "", "17.10"},
		{"18-latest", "3.0.0", "", "18.4"},
		{"14-latest", "2.9.0", "", "14.22"},
		{"15-latest", "2.9.0", "", "15.17"},
		{"16-latest", "2.9.0", "", "16.13"},
		{"17-latest", "2.9.0", "", "17.9"},
		{"18-latest", "2.9.0", "", "18.3"},
		{"13-latest", "2.8.2", "", "13.23"},
		{"14-latest", "2.8.2", "", "14.20"},
		{"15-latest", "2.8.2", "", "15.15"},
		{"16-latest", "2.8.2", "", "16.11"},
		{"17-latest", "2.8.2", "", "17.7"},
		{"18-latest", "2.8.2", "", "18.1"},
		{"13-latest", "2.8.1", "", "13.23"},
		{"14-latest", "2.8.1", "", "14.20"},
		{"15-latest", "2.8.1", "", "15.15"},
		{"16-latest", "2.8.1", "", "16.11"},
		{"17-latest", "2.8.1", "", "17.7"},
		{"18-latest", "2.8.1", "", "18.1"},
		{"13-latest", "2.8.0", "", "13.22"},
		{"14-latest", "2.8.0", "", "14.19"},
		{"15-latest", "2.8.0", "", "15.14"},
		{"16-latest", "2.8.0", "", "16.10"},
		{"17-latest", "2.8.0", "", "17.6"},
		{"13-latest", "2.7.0", "", "13.21"},
		{"14-latest", "2.7.0", "", "14.18"},
		{"15-latest", "2.7.0", "", "15.13"},
		{"16-latest", "2.7.0", "", "16.9"},
		{"17-latest", "2.7.0", "", "17.5.2"},
		{"13-latest", "2.6.0", "", "13.20"},
		{"14-latest", "2.6.0", "", "14.17"},
		{"15-latest", "2.6.0", "", "15.12"},
		{"16-latest", "2.6.0", "", "16.8"},
		{"17-latest", "2.6.0", "", "17.4"},
		{"12-latest", "2.5.1", "", "12.20"},
		{"13-latest", "2.5.1", "", "13.20"},
		{"14-latest", "2.5.1", "", "14.17"},
		{"15-latest", "2.5.1", "", "15.12"},
		{"16-latest", "2.5.1", "", "16.8"},
		{"12-latest", "2.5.0", "", "12.20"},
		{"13-latest", "2.5.0", "", "13.16"},
		{"14-latest", "2.5.0", "", "14.13"},
		{"15-latest", "2.5.0", "", "15.8"},
		{"16-latest", "2.5.0", "", "16.4"},
		{"12-latest", "2.4.1", "", "12.19"},
		{"13-latest", "2.4.1", "", "13.15"},
		{"14-latest", "2.4.1", "", "14.12"},
		{"15-latest", "2.4.1", "", "15.7"},
		{"16-latest", "2.4.1", "", "16.3"},
		{"12-latest", "2.4.0", "", "12.19"},
		{"13-latest", "2.4.0", "", "13.15"},
		{"14-latest", "2.4.0", "", "14.12"},
		{"15-latest", "2.4.0", "", "15.7"},
		{"16-latest", "2.4.0", "", "16.3"},
		{"12-latest", "2.3.1", "", "12.17"},
		{"13-latest", "2.3.1", "", "13.13"},
		{"14-latest", "2.3.1", "", "14.10"},
		{"15-latest", "2.3.1", "", "15.5"},
		{"16-latest", "2.3.1", "", "16.1"},
		{"12-latest", "2.3.0", "", "12.17"},
		{"13-latest", "2.3.0", "", "13.13"},
		{"14-latest", "2.3.0", "", "14.10"},
		{"15-latest", "2.3.0", "", "15.5"},
		{"16-latest", "2.3.0", "", "16.1"},
		{"12-latest", "2.2.0", "", "12.14"},
		{"13-latest", "2.2.0", "", "13.10"},
		{"14-latest", "2.2.0", "", "14.7"},
		{"15-latest", "2.2.0", "", "15.2"},
		{"12-latest", "1.1.0", "", "12.8"},
		{"13-latest", "1.1.0", "", "13.5"},
		{"14-latest", "1.1.0", "", "14.1"},
		{"12-latest", "1.3.0", "", "12.11"},
		{"13-latest", "1.3.0", "", "13.7"},
		{"14-latest", "1.3.0", "", "14.4"},
		{"12-latest", "1.4.0", "", "12.14"},
		{"13-latest", "1.4.0", "", "13.10"},
		{"14-latest", "1.4.0", "", "14.7"},
		{"12-latest", "1.5.0", "", "12.16"},
		{"13-latest", "1.5.0", "", "13.12"},
		{"14-latest", "1.5.0", "", "14.9"},
		{"12-latest", "1.5.1", "", "12.16"},
		{"13-latest", "1.5.1", "", "13.12"},
		{"14-latest", "1.5.1", "", "14.9"},
		{"12-latest", "1.6.0", "", "12.18"},
		{"13-latest", "1.6.0", "", "13.14"},
		{"14-latest", "1.6.0", "", "14.11"},

		// test with distribution suffix
		{"latest", "3.1.2", "14.25-2 - Percona Distribution", "14.25-4"},
		{"latest", "3.1.2", "14.25 - Percona Distribution", "14.25-4"},
		{"latest", "3.1.2", "15.20-2 - Percona Distribution", "15.20-4"},
		{"latest", "3.1.2", "15.20 - Percona Distribution", "15.20-4"},
		{"latest", "3.1.2", "16.16-2 - Percona Distribution", "16.16-4"},
		{"latest", "3.1.2", "16.16 - Percona Distribution", "16.16-4"},
		{"latest", "3.1.2", "17.12.1-2 - Percona Distribution", "17.12.1-4"},
		{"latest", "3.1.2", "17.12.1 - Percona Distribution", "17.12.1-4"},
		{"latest", "3.1.2", "18.7.1-2 - Percona Distribution", "18.7.1-4"},
		{"latest", "3.1.2", "18.7.1 - Percona Distribution", "18.7.1-4"},
		{"latest", "3.1.2", "19.0.1-2 - Percona Distribution", "19.0.1-4"},
		{"latest", "3.1.2", "19.0.1 - Percona Distribution", "19.0.1-4"},
		{"latest", "3.1.1", "14.25-2 - Percona Distribution", "14.25-2"},
		{"latest", "3.1.1", "14.25 - Percona Distribution", "14.25-2"},
		{"latest", "3.1.1", "15.20-2 - Percona Distribution", "15.20-2"},
		{"latest", "3.1.1", "15.20 - Percona Distribution", "15.20-2"},
		{"latest", "3.1.1", "16.16-2 - Percona Distribution", "16.16-2"},
		{"latest", "3.1.1", "16.16 - Percona Distribution", "16.16-2"},
		{"latest", "3.1.1", "17.12.1-2 - Percona Distribution", "17.12.1-2"},
		{"latest", "3.1.1", "17.12.1 - Percona Distribution", "17.12.1-2"},
		{"latest", "3.1.1", "18.7.1-2 - Percona Distribution", "18.7.1-2"},
		{"latest", "3.1.1", "18.7.1 - Percona Distribution", "18.7.1-2"},
		{"latest", "3.1.1", "19.0.1-2 - Percona Distribution", "19.0.1-2"},
		{"latest", "3.1.1", "19.0.1 - Percona Distribution", "19.0.1-2"},
		{"latest", "3.1.0", "14.24-3 - Percona Distribution", "14.24-3"},
		{"latest", "3.1.0", "14.24 - Percona Distribution", "14.24-3"},
		{"latest", "3.1.0", "15.19-3 - Percona Distribution", "15.19-3"},
		{"latest", "3.1.0", "15.19 - Percona Distribution", "15.19-3"},
		{"latest", "3.1.0", "16.15-3 - Percona Distribution", "16.15-3"},
		{"latest", "3.1.0", "16.15 - Percona Distribution", "16.15-3"},
		{"latest", "3.1.0", "17.11.1-3 - Percona Distribution", "17.11.1-3"},
		{"latest", "3.1.0", "17.11.1 - Percona Distribution", "17.11.1-3"},
		{"latest", "3.1.0", "18.6.1-3 - Percona Distribution", "18.6.1-3"},
		{"latest", "3.1.0", "18.6.1 - Percona Distribution", "18.6.1-3"},
		{"latest", "3.0.0", "14.23 - Percona Distribution", "14.23"},
		{"latest", "3.0.0", "15.18 - Percona Distribution", "15.18"},
		{"latest", "3.0.0", "16.14 - Percona Distribution", "16.14"},
		{"latest", "3.0.0", "17.10 - Percona Distribution", "17.10"},
		{"latest", "3.0.0", "18.4 - Percona Distribution", "18.4"},
		{"latest", "2.9.0", "14.22 - Percona Distribution", "14.22"},
		{"latest", "2.9.0", "15.17 - Percona Distribution", "15.17"},
		{"latest", "2.9.0", "16.13 - Percona Distribution", "16.13"},
		{"latest", "2.9.0", "17.9 - Percona Distribution", "17.9"},
		{"latest", "2.9.0", "18.3 - Percona Distribution", "18.3"},
		{"latest", "2.8.2", "13.23 - Percona Distribution", "13.23"},
		{"latest", "2.8.2", "14.20 - Percona Distribution", "14.20"},
		{"latest", "2.8.2", "15.5 - Percona Distribution", "15.15"},
		{"latest", "2.8.2", "16.11 - Percona Distribution", "16.11"},
		{"latest", "2.8.2", "17.7 - Percona Distribution", "17.7"},
		{"latest", "2.8.2", "18.1 - Percona Distribution", "18.1"},
		{"latest", "2.8.1", "13.23 - Percona Distribution", "13.23"},
		{"latest", "2.8.1", "14.20 - Percona Distribution", "14.20"},
		{"latest", "2.8.1", "15.5 - Percona Distribution", "15.15"},
		{"latest", "2.8.1", "16.11 - Percona Distribution", "16.11"},
		{"latest", "2.8.1", "17.7 - Percona Distribution", "17.7"},
		{"latest", "2.8.1", "18.1 - Percona Distribution", "18.1"},
		{"latest", "2.8.0", "13.22 - Percona Distribution", "13.22"},
		{"latest", "2.8.0", "14.19 - Percona Distribution", "14.19"},
		{"latest", "2.8.0", "15.14 - Percona Distribution", "15.14"},
		{"latest", "2.8.0", "16.10 - Percona Distribution", "16.10"},
		{"latest", "2.8.0", "17.6 - Percona Distribution", "17.6"},
		{"latest", "2.7.0", "13.21 - Percona Distribution", "13.21"},
		{"latest", "2.7.0", "14.18 - Percona Distribution", "14.18"},
		{"latest", "2.7.0", "15.13 - Percona Distribution", "15.13"},
		{"latest", "2.7.0", "16.9 - Percona Distribution", "16.9"},
		{"latest", "2.7.0", "17.5.2 - Percona Distribution", "17.5.2"},
		{"latest", "2.6.0", "13.20 - Percona Distribution", "13.20"},
		{"latest", "2.6.0", "14.17 - Percona Distribution", "14.17"},
		{"latest", "2.6.0", "15.12 - Percona Distribution", "15.12"},
		{"latest", "2.6.0", "16.8 - Percona Distribution", "16.8"},
		{"latest", "2.6.0", "17.4 - Percona Distribution", "17.4"},
		{"latest", "2.5.1", "12.20 - Percona Distribution", "12.20"},
		{"latest", "2.5.1", "13.20 - Percona Distribution", "13.20"},
		{"latest", "2.5.1", "14.17 - Percona Distribution", "14.17"},
		{"latest", "2.5.1", "15.12 - Percona Distribution", "15.12"},
		{"latest", "2.5.1", "16.8 - Percona Distribution", "16.8"},
		{"latest", "2.5.0", "12.20 - Percona Distribution", "12.20"},
		{"latest", "2.5.0", "13.16 - Percona Distribution", "13.16"},
		{"latest", "2.5.0", "14.13 - Percona Distribution", "14.13"},
		{"latest", "2.5.0", "15.8 - Percona Distribution", "15.8"},
		{"latest", "2.5.0", "16.4 - Percona Distribution", "16.4"},
		{"latest", "2.4.1", "12.19 - Percona Distribution", "12.19"},
		{"latest", "2.4.1", "13.15 - Percona Distribution", "13.15"},
		{"latest", "2.4.1", "14.12 - Percona Distribution", "14.12"},
		{"latest", "2.4.1", "15.7 - Percona Distribution", "15.7"},
		{"latest", "2.4.1", "16.3 - Percona Distribution", "16.3"},
		{"latest", "2.4.0", "12.19 - Percona Distribution", "12.19"},
		{"latest", "2.4.0", "13.15 - Percona Distribution", "13.15"},
		{"latest", "2.4.0", "14.12 - Percona Distribution", "14.12"},
		{"latest", "2.4.0", "15.7 - Percona Distribution", "15.7"},
		{"latest", "2.4.0", "16.3 - Percona Distribution", "16.3"},
		{"latest", "2.3.1", "12.17 - Percona Distribution", "12.17"},
		{"latest", "2.3.1", "13.13 - Percona Distribution", "13.13"},
		{"latest", "2.3.1", "14.10 - Percona Distribution", "14.10"},
		{"latest", "2.3.1", "15.5 - Percona Distribution", "15.5"},
		{"latest", "2.3.1", "16.1 - Percona Distribution", "16.1"},
		{"latest", "2.3.0", "12.17 - Percona Distribution", "12.17"},
		{"latest", "2.3.0", "13.13 - Percona Distribution", "13.13"},
		{"latest", "2.3.0", "14.10 - Percona Distribution", "14.10"},
		{"latest", "2.3.0", "15.5 - Percona Distribution", "15.5"},
		{"latest", "2.3.0", "16.1 - Percona Distribution", "16.1"},
		{"latest", "2.2.0", "12.14 - Percona Distribution", "12.14"},
		{"latest", "2.2.0", "13.10 - Percona Distribution", "13.10"},
		{"latest", "2.2.0", "14.7 - Percona Distribution", "14.7"},
		{"latest", "2.2.0", "15.2 - Percona Distribution", "15.2"},
	}

	for _, c := range cases {
		params := &version_service.VersionServiceApplyParams{
			Apply:           c.apply,
			OperatorVersion: c.operator,
			Product:         "pg-operator",
		}
		params.WithTimeout(2 * time.Second)
		if c.dbVersion != "" {
			params.DatabaseVersion = &c.dbVersion
		}

		resp, err := cli.VersionService.VersionServiceApply(params)
		assert.NoError(t, err)

		v := getVersion(resp.Payload.Versions[0].Matrix.Postgresql)
		assert.Equal(t, c.version, v)
	}
}

func TestApplyPGReturnedDependencies(t *testing.T) {
	cli := cli()

	cases := []struct {
		apply     string
		operator  string
		dbVersion string
		pg        string
		sidecar   string
	}{
		{"latest", "3.1.2", "", "19.0.1-4", "19.0.1-4"},
		{"recommended", "3.1.2", "", "18.7.1-4", "18.7.1-4"},
		{"recommended", "3.1.2", "19.0", "19.0.1-4", "19.0.1-4"},
		{"latest", "3.1.2", "19.0.1-4", "19.0.1-4", "19.0.1-4"},
		{"latest", "3.1.2", "18.7.1-4", "18.7.1-4", "18.7.1-4"},
		{"latest", "3.1.2", "18.6.1-3", "18.7.1-4", "18.7.1-4"},
		{"latest", "3.1.2", "18.7.1-2", "18.7.1-4", "18.7.1-4"},
		{"latest", "3.1.2", "17.12.1-4", "17.12.1-4", "17.12.1-4"},
		{"latest", "3.1.2", "16.16-4", "16.16-4", "16.16-4"},
		{"latest", "3.1.2", "15.20-4", "15.20-4", "15.20-4"},
		{"latest", "3.1.2", "14.25-4", "14.25-4", "14.25-4"},
		{"19-latest", "3.1.2", "", "19.0.1-4", "19.0.1-4"},
		{"18-latest", "3.1.2", "", "18.7.1-4", "18.7.1-4"},
		{"17-latest", "3.1.2", "", "17.12.1-4", "17.12.1-4"},
		{"16-latest", "3.1.2", "", "16.16-4", "16.16-4"},
		{"15-latest", "3.1.2", "", "15.20-4", "15.20-4"},
		{"14-latest", "3.1.2", "", "14.25-4", "14.25-4"},
		{"19.0.1-4", "3.1.2", "", "19.0.1-4", "19.0.1-4"},
		{"18.7.1-4", "3.1.2", "", "18.7.1-4", "18.7.1-4"},
		{"17.12.1-4", "3.1.2", "", "17.12.1-4", "17.12.1-4"},
		{"16.16-4", "3.1.2", "", "16.16-4", "16.16-4"},
		{"15.20-4", "3.1.2", "", "15.20-4", "15.20-4"},
		{"14.25-4", "3.1.2", "", "14.25-4", "14.25-4"},
		{"latest", "3.1.1", "", "19.0.1-2", "19.0.1-2"},
		{"recommended", "3.1.1", "", "18.7.1-2", "18.7.1-2"},
		{"recommended", "3.1.1", "19.0", "19.0.1-2", "19.0.1-2"},
		{"latest", "3.1.1", "19.0.1-2", "19.0.1-2", "19.0.1-2"},
		{"latest", "3.1.1", "18.7.1-2", "18.7.1-2", "18.7.1-2"},
		{"latest", "3.1.1", "18.6.1-3", "18.7.1-2", "18.7.1-2"},
		{"latest", "3.1.1", "17.12.1-2", "17.12.1-2", "17.12.1-2"},
		{"latest", "3.1.1", "16.16-2", "16.16-2", "16.16-2"},
		{"latest", "3.1.1", "15.20-2", "15.20-2", "15.20-2"},
		{"latest", "3.1.1", "14.25-2", "14.25-2", "14.25-2"},
		{"19-latest", "3.1.1", "", "19.0.1-2", "19.0.1-2"},
		{"18-latest", "3.1.1", "", "18.7.1-2", "18.7.1-2"},
		{"17-latest", "3.1.1", "", "17.12.1-2", "17.12.1-2"},
		{"16-latest", "3.1.1", "", "16.16-2", "16.16-2"},
		{"15-latest", "3.1.1", "", "15.20-2", "15.20-2"},
		{"14-latest", "3.1.1", "", "14.25-2", "14.25-2"},
		{"19.0.1-2", "3.1.1", "", "19.0.1-2", "19.0.1-2"},
		{"18.7.1-2", "3.1.1", "", "18.7.1-2", "18.7.1-2"},
		{"17.12.1-2", "3.1.1", "", "17.12.1-2", "17.12.1-2"},
		{"16.16-2", "3.1.1", "", "16.16-2", "16.16-2"},
		{"15.20-2", "3.1.1", "", "15.20-2", "15.20-2"},
		{"14.25-2", "3.1.1", "", "14.25-2", "14.25-2"},
		{"latest", "3.1.0", "", "18.6.1-3", "18.6.1-3"},
		{"recommended", "3.1.0", "", "18.6.1-3", "18.6.1-3"},
		{"latest", "3.1.0", "18.6.1-3", "18.6.1-3", "18.6.1-3"},
		{"latest", "3.1.0", "17.11.1-3", "17.11.1-3", "17.11.1-3"},
		{"latest", "3.1.0", "16.15-3", "16.15-3", "16.15-3"},
		{"latest", "3.1.0", "15.19-3", "15.19-3", "15.19-3"},
		{"latest", "3.1.0", "14.24-3", "14.24-3", "14.24-3"},
		{"18-latest", "3.1.0", "", "18.6.1-3", "18.6.1-3"},
		{"17-latest", "3.1.0", "", "17.11.1-3", "17.11.1-3"},
		{"16-latest", "3.1.0", "", "16.15-3", "16.15-3"},
		{"15-latest", "3.1.0", "", "15.19-3", "15.19-3"},
		{"14-latest", "3.1.0", "", "14.24-3", "14.24-3"},
		{"18.6.1-3", "3.1.0", "", "18.6.1-3", "18.6.1-3"},
		{"17.11.1-3", "3.1.0", "", "17.11.1-3", "17.11.1-3"},
		{"16.15-3", "3.1.0", "", "16.15-3", "16.15-3"},
		{"15.19-3", "3.1.0", "", "15.19-3", "15.19-3"},
		{"14.24-3", "3.1.0", "", "14.24-3", "14.24-3"},
		{"18.6.1", "3.1.0", "", "18.6.1", "18.6.1"},
		{"17.11.1", "3.1.0", "", "17.11.1", "17.11.1"},
		{"16.15", "3.1.0", "", "16.15", "16.15"},
		{"15.19", "3.1.0", "", "15.19", "15.19"},
		{"14.24", "3.1.0", "", "14.24", "14.24"},
		{"latest", "3.0.0", "", "18.4", "18.4"},
		{"latest", "3.0.0", "16.14", "16.14", "16.14"},
	}

	for _, c := range cases {
		t.Run(c.apply+"/"+c.operator+"/"+c.dbVersion, func(t *testing.T) {
			params := &version_service.VersionServiceApplyParams{
				Apply:           c.apply,
				OperatorVersion: c.operator,
				Product:         "pg-operator",
			}
			params.WithTimeout(2 * time.Second)
			if c.dbVersion != "" {
				params.DatabaseVersion = &c.dbVersion
			}

			resp, err := cli.VersionService.VersionServiceApply(params)
			assert.NoError(t, err)

			matrix := resp.Payload.Versions[0].Matrix
			assert.Equal(t, c.pg, getVersion(matrix.Postgresql), "postgresql")
			assert.Len(t, matrix.Pgbackrest, 1)
			assert.Len(t, matrix.Pgbouncer, 1)
			assert.Len(t, matrix.Postgis, 1)
			assert.Equal(t, c.sidecar, getVersion(matrix.Pgbackrest), "pgbackrest")
			assert.Equal(t, c.sidecar, getVersion(matrix.Pgbouncer), "pgbouncer")
			assert.Equal(t, c.sidecar, getVersion(matrix.Postgis), "postgis")
		})
	}
}

func TestApplyPSReturnedVersions(t *testing.T) {
	cli := cli()
	v80 := "8.0"
	v84 := "8.4"
	v97 := "9.7"

	cases := []struct {
		apply     string
		operator  string
		dbVersion *string
		version   string
	}{
		// test latest
		{"latest", "1.3.1", nil, "9.7.4-4"},
		{"latest", "1.3.0", nil, "9.7.2-2"},
		{"latest", "1.2.0", nil, "8.4.10-10"},
		{"latest", "1.1.0", nil, "8.4.8-8"},
		{"latest", "1.0.0", nil, "8.4.6-6"},
		{"latest", "0.12.0", nil, "8.4.6-6"},
		{"latest", "0.11.0", nil, "8.4.5-5"},
		{"latest", "0.10.0", nil, "8.0.42-33"},
		{"latest", "0.9.0", nil, "8.0.40-31"},
		{"latest", "0.8.0", nil, "8.0.36-28"},
		{"latest", "0.7.0", nil, "8.0.36-28"},
		{"latest", "0.6.0", nil, "8.0.33-25"},
		{"latest", "0.5.0", nil, "8.0.32-24"},
		{"latest", "1.3.1", &v97, "9.7.4-4"},
		{"latest", "1.3.1", &v84, "8.4.13-13"},
		{"latest", "1.3.1", &v80, "8.0.46-37"},
		{"latest", "1.3.0", &v97, "9.7.2-2"},
		{"latest", "1.3.0", &v84, "8.4.11-11"},
		{"latest", "1.2.0", &v84, "8.4.10-10"},
		{"latest", "1.1.0", &v84, "8.4.8-8"},
		{"latest", "1.0.0", &v84, "8.4.6-6"},
		{"latest", "0.12.0", &v84, "8.4.6-6"},
		{"latest", "0.11.0", &v84, "8.4.5-5"},
		{"latest", "1.3.0", &v80, "8.0.46-37"},
		{"latest", "1.2.0", &v80, "8.0.46-37"},
		{"latest", "1.1.0", &v80, "8.0.45-36"},
		{"latest", "1.0.0", &v80, "8.0.43-34"},
		{"latest", "0.12.0", &v80, "8.0.43-34"},
		{"latest", "0.11.0", &v80, "8.0.42-33"},

		// test recommended
		{"recommended", "1.3.1", nil, "8.4.13-13"},
		{"recommended", "1.3.0", nil, "8.4.11-11"},
		{"recommended", "1.2.0", nil, "8.4.10-10"},
		{"recommended", "1.1.0", nil, "8.4.8-8"},
		{"recommended", "1.0.0", nil, "8.4.6-6"},
		{"recommended", "0.12.0", nil, "8.4.6-6"},
		{"recommended", "0.11.0", nil, "8.0.42-33"},
		{"recommended", "0.10.0", nil, "8.0.42-33"},
		{"recommended", "0.9.0", nil, "8.0.40-31"},
		{"recommended", "0.8.0", nil, "8.0.36-28"},
		{"recommended", "0.7.0", nil, "8.0.36-28"},
		{"recommended", "0.6.0", nil, "8.0.33-25"},
		{"recommended", "0.5.0", nil, "8.0.32-24"},
		{"recommended", "1.3.1", &v97, "9.7.4-4"},
		{"recommended", "1.3.1", &v84, "8.4.13-13"},
		{"recommended", "1.3.1", &v80, "8.0.46-37"},
		{"recommended", "1.3.0", &v97, "9.7.2-2"},
		{"recommended", "1.3.0", &v84, "8.4.11-11"},
		{"recommended", "1.2.0", &v84, "8.4.10-10"},
		{"recommended", "1.1.0", &v84, "8.4.8-8"},
		{"recommended", "1.0.0", &v84, "8.4.6-6"},
		{"recommended", "0.12.0", &v84, "8.4.6-6"},
		{"recommended", "1.3.0", &v80, "8.0.46-37"},
		{"recommended", "1.2.0", &v80, "8.0.46-37"},
		{"recommended", "1.1.0", &v80, "8.0.45-36"},
		{"recommended", "1.0.0", &v80, "8.0.43-34"},
		{"recommended", "0.12.0", &v80, "8.0.43-34"},
		{"recommended", "0.11.0", &v80, "8.0.42-33"},

		// test exact
		{"9.7.4", "1.3.1", nil, "9.7.4-4"},
		{"8.4.13", "1.3.1", nil, "8.4.13-13"},
		{"8.0.46", "1.3.1", nil, "8.0.46-37"},
		{"9.7.2", "1.3.0", nil, "9.7.2-2"},
		{"8.4.11", "1.3.0", nil, "8.4.11-11"},
		{"8.4.10", "1.3.0", nil, "8.4.10-10"},
		{"8.0.46", "1.3.0", nil, "8.0.46-37"},
		{"8.4.10", "1.2.0", nil, "8.4.10-10"},
		{"8.0.46", "1.2.0", nil, "8.0.46-37"},
		{"8.4.8", "1.1.0", nil, "8.4.8-8"},
		{"8.0.45", "1.1.0", nil, "8.0.45-36"},
		{"8.4.6", "1.0.0", nil, "8.4.6-6"},
		{"8.0.43", "1.0.0", nil, "8.0.43-34"},
		{"8.4.6", "0.12.0", nil, "8.4.6-6"},
		{"8.0.43", "0.12.0", nil, "8.0.43-34"},
		{"8.0.42", "0.11.0", nil, "8.0.42-33"},
		{"8.0.42", "0.10.0", nil, "8.0.42-33"},
		{"8.0.40", "0.9.0", nil, "8.0.40-31"},
		{"8.0.36", "0.8.0", nil, "8.0.36-28"},
		{"8.0.32", "0.7.0", nil, "8.0.32-24"},
		{"8.0.32", "0.6.0", nil, "8.0.32-24"},
		{"8.0.30", "0.5.0", nil, "8.0.30-22"},

		//test with suffix
		{"9.7-latest", "1.3.1", nil, "9.7.4-4"},
		{"8.4-latest", "1.3.1", nil, "8.4.13-13"},
		{"8.0-latest", "1.3.1", nil, "8.0.46-37"},
		{"9.7-latest", "1.3.0", nil, "9.7.2-2"},
		{"8.4-latest", "1.3.0", nil, "8.4.11-11"},
		{"8.4-latest", "1.2.0", nil, "8.4.10-10"},
		{"8.4-latest", "1.1.0", nil, "8.4.8-8"},
		{"8.4-latest", "1.0.0", nil, "8.4.6-6"},
		{"8.4-latest", "0.12.0", nil, "8.4.6-6"},
		{"8.4-latest", "0.11.0", nil, "8.4.5-5"},
		{"8.0-latest", "1.3.0", nil, "8.0.46-37"},
		{"8.0-latest", "1.2.0", nil, "8.0.46-37"},
		{"8.0-latest", "1.1.0", nil, "8.0.45-36"},
		{"8.0-latest", "1.0.0", nil, "8.0.43-34"},
		{"8.0-latest", "0.12.0", nil, "8.0.43-34"},
		{"8.0-latest", "0.11.0", nil, "8.0.42-33"},
		{"8.0-latest", "0.10.0", nil, "8.0.42-33"},
		{"8.0-latest", "0.9.0", nil, "8.0.40-31"},
		{"8.0-latest", "0.8.0", nil, "8.0.36-28"},
		{"8.0-latest", "0.7.0", nil, "8.0.36-28"},
		{"8.0-latest", "0.6.0", nil, "8.0.33-25"},
		{"8.0-latest", "0.5.0", nil, "8.0.32-24"},
		{"9.7-recommended", "1.3.1", nil, "9.7.4-4"},
		{"8.4-recommended", "1.3.1", nil, "8.4.13-13"},
		{"8.0-recommended", "1.3.1", nil, "8.0.46-37"},
		{"9.7-recommended", "1.3.0", nil, "9.7.2-2"},
		{"8.4-recommended", "1.3.0", nil, "8.4.11-11"},
		{"8.4-recommended", "1.2.0", nil, "8.4.10-10"},
		{"8.4-recommended", "1.1.0", nil, "8.4.8-8"},
		{"8.4-recommended", "1.0.0", nil, "8.4.6-6"},
		{"8.4-recommended", "0.12.0", nil, "8.4.6-6"},
		{"8.0-recommended", "1.3.0", nil, "8.0.46-37"},
		{"8.0-recommended", "1.2.0", nil, "8.0.46-37"},
		{"8.0-recommended", "1.1.0", nil, "8.0.45-36"},
		{"8.0-recommended", "1.0.0", nil, "8.0.43-34"},
		{"8.0-recommended", "0.12.0", nil, "8.0.43-34"},
		{"8.0-recommended", "0.11.0", nil, "8.0.42-33"},
		{"8.0-recommended", "0.10.0", nil, "8.0.42-33"},
		{"8.0-recommended", "0.9.0", nil, "8.0.40-31"},
		{"8.0-recommended", "0.8.0", nil, "8.0.36-28"},
		{"8.0-recommended", "0.7.0", nil, "8.0.36-28"},
		{"8.0-recommended", "0.6.0", nil, "8.0.33-25"},
		{"8.0-recommended", "0.5.0", nil, "8.0.32-24"},
	}

	for _, c := range cases {
		params := &version_service.VersionServiceApplyParams{
			Apply:           c.apply,
			OperatorVersion: c.operator,
			Product:         "ps-operator",
		}
		params.WithTimeout(2 * time.Second)

		if c.dbVersion != nil {
			params.DatabaseVersion = c.dbVersion
		}

		resp, err := cli.VersionService.VersionServiceApply(params)
		assert.NoError(t, err)

		v := getVersion(resp.Payload.Versions[0].Matrix.Mysql)
		assert.Equal(t, c.version, v)
	}
}

// ps-operator ships a router and a backup image per MySQL release branch, tied
// to the resolved MySQL version by sources/operator.*.ps-operator.dep.json
func TestApplyPsBranchDependencies(t *testing.T) {
	cli := cli()

	cases := []struct {
		operator string
		apply    string
		mysql    string
		router   string
		backup   string
	}{
		{"1.3.0", "8.0-recommended", "8.0.46-37", "8.0.46-37.1", "8.0.35-36.1"},
		{"1.3.0", "8.4-recommended", "8.4.11-11", "8.4.11-11.1", "8.4.0-7.1"},
		{"1.3.0", "9.7-recommended", "9.7.2-2", "9.7.2-2.1", "9.7.1-rc1.1"},
		{"1.3.0", "latest", "9.7.2-2", "9.7.2-2.1", "9.7.1-rc1.1"},
		{"1.3.0", "recommended", "8.4.11-11", "8.4.11-11.1", "8.4.0-7.1"},

		{"1.3.1", "8.0-recommended", "8.0.46-37", "8.0.46-37.1", "8.0.35-36.1"},
		{"1.3.1", "8.4-recommended", "8.4.13-13", "8.4.13-13.1", "8.4.0-8.1"},
		{"1.3.1", "9.7-recommended", "9.7.4-4", "9.7.4-4.1", "9.7.2-3.1"},
		{"1.3.1", "latest", "9.7.4-4", "9.7.4-4.1", "9.7.2-3.1"},
		{"1.3.1", "recommended", "8.4.13-13", "8.4.13-13.1", "8.4.0-8.1"},
	}

	for _, c := range cases {
		params := &version_service.VersionServiceApplyParams{
			Apply:           c.apply,
			OperatorVersion: c.operator,
			Product:         "ps-operator",
		}
		params.WithTimeout(2 * time.Second)

		resp, err := cli.VersionService.VersionServiceApply(params)
		if !assert.NoError(t, err, "operator %s apply %s", c.operator, c.apply) {
			continue
		}

		assert.Equal(t, c.mysql, getVersion(resp.Payload.Versions[0].Matrix.Mysql), "mysql for operator %s apply %s", c.operator, c.apply)
		assert.Equal(t, c.router, getVersion(resp.Payload.Versions[0].Matrix.Router), "router for operator %s apply %s", c.operator, c.apply)
		assert.Equal(t, c.backup, getVersion(resp.Payload.Versions[0].Matrix.Backup), "backup for operator %s apply %s", c.operator, c.apply)
	}
}

func TestPmmServerUnimplemented(t *testing.T) {
	cli := cli()

	params := &version_service.VersionServiceApplyParams{
		Apply:           "latest",
		OperatorVersion: "1.8.0",
		Product:         "pmm-server",
	}
	params.WithTimeout(2 * time.Second)

	_, err := cli.VersionService.VersionServiceApply(params)
	assert.Error(t, err, "error expected - apply should not be implemented for pmm-server")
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

	cli := client.NewHTTPClientWithConfig(nil, &client.TransportConfig{
		Host:    host,
		Schemes: []string{"http"},
	})

	return cli
}
