package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/internal/testutil"
	"github.com/kumo-group/koauth/plugin/report/model"
	reportPlugin "github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
	"github.com/stretchr/testify/require"
)

func TestPreviewReportAcceptsUnsavedDefinition(t *testing.T) {
	testutil.InitNopLogger()
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/report/previewReport", strings.NewReader(`{
		"definition": {
			"schemaVersion": 1,
			"blocks": [
				{"key": "intro", "type": "text", "title": "简介", "content": "当前草稿"}
			]
		}
	}`))
	c.Request.Header.Set("Content-Type", "application/json")

	API.Report.PreviewReport(c)

	var payload struct {
		Code int `json:"code"`
		Data struct {
			ReportID   uint `json:"reportID"`
			RevisionID uint `json:"revisionID"`
			Blocks     []struct {
				Key string `json:"key"`
			} `json:"blocks"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload))
	require.Zero(t, payload.Code)
	require.Zero(t, payload.Data.ReportID)
	require.Zero(t, payload.Data.RevisionID)
	require.Len(t, payload.Data.Blocks, 1)
	require.Equal(t, "intro", payload.Data.Blocks[0].Key)
}

func TestDownloadArtifactReadsPrivateLocalFile(t *testing.T) {
	testutil.NewMemoryDB(t, model.AllModels()...)
	privateRoot := t.TempDir()
	publicRoot := t.TempDir()
	oldOssType := global.KMA_CONFIG.System.OssType
	oldStorePath := global.KMA_CONFIG.Local.StorePath
	oldReportConfig := reportPlugin.GetConfig()
	global.KMA_CONFIG.System.OssType = "local"
	global.KMA_CONFIG.Local.StorePath = publicRoot
	value := oldReportConfig
	value.ArtifactLocalPath = privateRoot
	reportPlugin.SetConfig(value)
	t.Cleanup(func() {
		global.KMA_CONFIG.System.OssType = oldOssType
		global.KMA_CONFIG.Local.StorePath = oldStorePath
		reportPlugin.SetConfig(oldReportConfig)
	})

	report := model.Report{Name: "月报", Code: "monthly", Status: model.ReportStatusEnabled, Version: 1}
	require.NoError(t, global.KMA_DB.Create(&report).Error)
	revision := model.Revision{ReportID: report.ID, Revision: 1, SchemaVersion: 1, DefinitionJSON: []byte(`{}`), ContractHash: strings.Repeat("0", 64), AuthorUserID: 1}
	require.NoError(t, global.KMA_DB.Create(&revision).Error)
	run := model.Run{ReportID: report.ID, RevisionID: revision.ID, Trigger: model.RunTriggerManual, Format: model.ExportFormatCSV, Status: model.RunStatusSuccess, RequestedBy: 1, RequestedAuthority: 888, IdempotencyKey: "download-private-local"}
	require.NoError(t, global.KMA_DB.Create(&run).Error)
	content := []byte("name,total\n研发,12\n")
	artifact := model.Artifact{RunID: run.ID, StorageKey: "private.csv", StorageRoot: privateRoot, FileName: "月报.csv", ContentType: "text/csv", Size: int64(len(content)), SHA256: strings.Repeat("0", 64)}
	require.NoError(t, global.KMA_DB.Create(&artifact).Error)
	require.NoError(t, os.WriteFile(filepath.Join(privateRoot, artifact.StorageKey), content, 0o600))

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	request := httptest.NewRequest(http.MethodGet, "/report/downloadArtifact?runID="+stringID(run.ID), nil)
	request = request.WithContext(datascope.WithIdentity(context.Background(), &datascope.Identity{UserID: 1, AuthorityID: 888, Scope: datascope.ScopeAll}))
	c.Request = request

	API.Report.DownloadArtifact(c)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, content, recorder.Body.Bytes())
	require.Equal(t, "private, no-store", recorder.Header().Get("Cache-Control"))
	require.Contains(t, recorder.Header().Get("Content-Disposition"), "attachment")
	require.Contains(t, strings.ToLower(recorder.Header().Get("Content-Disposition")), "utf-8''")
}

func TestDownloadArtifactReadsRemoteFileThroughReportPlugin(t *testing.T) {
	testutil.NewMemoryDB(t, model.AllModels()...)
	oldOssType := global.KMA_CONFIG.System.OssType
	global.KMA_CONFIG.System.OssType = "report-test-url"
	t.Cleanup(func() {
		global.KMA_CONFIG.System.OssType = oldOssType
	})

	content := []byte("name,total\n研发,12\n")
	artifactServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.Equal(t, "/report.csv", request.URL.Path)
		writer.Header().Set("Content-Type", "text/csv")
		_, err := writer.Write(content)
		require.NoError(t, err)
	}))
	defer artifactServer.Close()

	report := model.Report{Name: "远端月报", Code: "remote-monthly", Status: model.ReportStatusEnabled, Version: 1}
	require.NoError(t, global.KMA_DB.Create(&report).Error)
	revision := model.Revision{ReportID: report.ID, Revision: 1, SchemaVersion: 1, DefinitionJSON: []byte(`{}`), ContractHash: strings.Repeat("0", 64), AuthorUserID: 1}
	require.NoError(t, global.KMA_DB.Create(&revision).Error)
	run := model.Run{ReportID: report.ID, RevisionID: revision.ID, Trigger: model.RunTriggerManual, Format: model.ExportFormatCSV, Status: model.RunStatusSuccess, RequestedBy: 1, RequestedAuthority: 888, IdempotencyKey: "download-remote"}
	require.NoError(t, global.KMA_DB.Create(&run).Error)
	artifact := model.Artifact{RunID: run.ID, StorageKey: "remote.csv", StorageURL: artifactServer.URL + "/report.csv", FileName: "远端月报.csv", ContentType: "text/csv", Size: int64(len(content)), SHA256: strings.Repeat("0", 64)}
	require.NoError(t, global.KMA_DB.Create(&artifact).Error)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	request := httptest.NewRequest(http.MethodGet, "/report/downloadArtifact?runID="+stringID(run.ID), nil)
	request = request.WithContext(datascope.WithIdentity(context.Background(), &datascope.Identity{UserID: 1, AuthorityID: 888, Scope: datascope.ScopeAll}))
	c.Request = request

	API.Report.DownloadArtifact(c)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, content, recorder.Body.Bytes())
	require.Equal(t, "private, no-store", recorder.Header().Get("Cache-Control"))
	require.Contains(t, recorder.Header().Get("Content-Disposition"), "attachment")
}

func stringID(id uint) string {
	return fmt.Sprintf("%d", id)
}
