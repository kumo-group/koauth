package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	"github.com/kumo-group/koauth/model/system"
	reportConfig "github.com/kumo-group/koauth/plugin/report/config"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	systemService "github.com/kumo-group/koauth/service/system"
	"github.com/kumo-group/koauth/utils/datascope"
	"github.com/kumo-group/koauth/utils/upload"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

const exportChunkSize = 1000

func processExportRun(parent context.Context, run model.Run) error {
	ctx, cancel := context.WithTimeout(parent, time.Duration(plugin.GetConfig().ExportTimeout)*time.Second)
	defer cancel()
	identity, err := buildRunIdentity(ctx, run.RequestedBy, run.RequestedAuthority)
	if err != nil {
		return validationError("导出执行身份已失效")
	}
	ctx = datascope.WithIdentity(ctx, identity)
	permission, err := reportPermissionFor(ctx, global.KMA_DB, run.ReportID)
	if err != nil || !permission.CanExport {
		return ErrReportForbidden
	}
	var report model.Report
	if err = global.KMA_DB.WithContext(ctx).First(&report, run.ReportID).Error; err != nil {
		return normalizeNotFound(err)
	}
	if report.Status != model.ReportStatusEnabled {
		return validationError("报表已停用")
	}
	var revision model.Revision
	if err = global.KMA_DB.WithContext(ctx).Where("id = ? AND report_id = ?", run.RevisionID, run.ReportID).First(&revision).Error; err != nil {
		return normalizeNotFound(err)
	}
	var definition model.Definition
	if err = json.Unmarshal(revision.DefinitionJSON, &definition); err != nil {
		return fmt.Errorf("报表定义损坏: %w", err)
	}
	var parameters map[string]any
	if len(run.ParametersJSON) > 0 {
		if err = json.Unmarshal(run.ParametersJSON, &parameters); err != nil {
			return validationError("导出参数损坏")
		}
	}
	path, fileName, contentType, rowCount, err := streamExportFile(ctx, run, report, definition, parameters)
	if err != nil {
		return err
	}
	defer os.Remove(path)
	artifact, err := storeArtifact(ctx, run, path, fileName, contentType)
	if err != nil {
		return err
	}
	artifact.RunID = run.ID
	err = global.KMA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&artifact).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		updated := tx.Model(&model.Run{}).Where("id = ? AND status = ? AND lease_owner = ?", run.ID, model.RunStatusRunning, run.LeaseOwner).Updates(map[string]any{
			"status": model.RunStatusSuccess, "finished_at": now, "duration_ms": now.Sub(*run.StartedAt).Milliseconds(),
			"row_count": rowCount, "lease_owner": "", "lease_until": nil,
		})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return errors.New("报表任务租约已失效")
		}
		return createDeliveryOutbox(tx, run)
	})
	if err != nil {
		if cleanupErr := deleteArtifactObject(ctx, artifact); cleanupErr != nil && !storageObjectMissing(cleanupErr) {
			logger.WithCtx(ctx).Mod("report").Err(cleanupErr).Field("storage_key", artifact.StorageKey).Error("清理未落库报表产物失败")
		}
		return err
	}
	if run.ScheduleID != nil {
		wakeDeliveryWorker()
	}
	return nil
}

func buildRunIdentity(ctx context.Context, userID, authorityID uint) (*datascope.Identity, error) {
	var user system.SysUser
	if err := global.KMA_DB.WithContext(ctx).Select("id", "authority_id", "enable").First(&user, userID).Error; err != nil || user.Enable != 1 {
		return nil, ErrReportForbidden
	}
	valid := user.AuthorityId == authorityID
	if !valid {
		var count int64
		if err := global.KMA_DB.WithContext(ctx).Model(&system.SysUserAuthority{}).
			Where("sys_user_id = ? AND sys_authority_authority_id = ?", userID, authorityID).Count(&count).Error; err != nil {
			return nil, err
		}
		valid = count > 0
	}
	if !valid {
		return nil, ErrReportForbidden
	}
	return systemService.DataScopeServiceApp.BuildIdentity(ctx, userID, authorityID)
}

func runCanceled(ctx context.Context, runID uint) (bool, error) {
	var canceled bool
	err := global.KMA_DB.WithContext(ctx).Model(&model.Run{}).Where("id = ?", runID).Select("cancel_requested").Scan(&canceled).Error
	return canceled, err
}

func storeArtifact(ctx context.Context, run model.Run, path, fileName, contentType string) (model.Artifact, error) {
	file, err := os.Open(path)
	if err != nil {
		return model.Artifact{}, err
	}
	hash := sha256.New()
	size, err := io.Copy(hash, file)
	file.Close()
	if err != nil {
		return model.Artifact{}, err
	}
	limits := plugin.GetConfig()
	if size > int64(limits.MaxFileSizeMB)*1024*1024 {
		return model.Artifact{}, fmt.Errorf("%w: 文件超过 %dMB", ErrReportLimit, limits.MaxFileSizeMB)
	}
	var key string
	var storageRoot string
	var storageURL string
	if isLocalArtifactStorage() {
		storageRoot = artifactLocalRoot(limits)
		key, err = storeLocalArtifact(ctx, run.ID, path, fileName, limits)
	} else {
		var headerCleanup func()
		var header *multipart.FileHeader
		header, headerCleanup, err = upload.BuildFileHeader(path, "report", fmt.Sprintf("report_%d_%s", run.ID, fileName))
		if err == nil {
			defer headerCleanup()
			storageURL, key, err = upload.NewOss().UploadFile(ctx, header)
		}
	}
	if err != nil {
		return model.Artifact{}, err
	}
	expires := time.Now().UTC().AddDate(0, 0, limits.ArtifactRetentionDays)
	return model.Artifact{StorageKey: key, StorageRoot: storageRoot, StorageURL: storageURL, FileName: fileName, ContentType: contentType, Size: size, SHA256: hex.EncodeToString(hash.Sum(nil)), ExpiresAt: &expires}, nil
}

func storeLocalArtifact(ctx context.Context, runID uint, sourcePath, fileName string, limits reportConfig.Config) (string, error) {
	if err := checkArtifactStorageConfig(ctx, limits, false); err != nil {
		return "", err
	}
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate report artifact key: %w", err)
	}
	extension := strings.ToLower(filepath.Ext(fileName))
	if extension != ".csv" && extension != ".xlsx" && extension != ".pdf" {
		return "", validationError("报表导出格式不合法")
	}
	key := fmt.Sprintf("report_%d_%s%s", runID, hex.EncodeToString(randomBytes), extension)
	destination, err := LocalArtifactPathAt(limits.ArtifactLocalPath, key)
	if err != nil {
		return "", err
	}
	partial := destination + ".part"
	source, err := os.Open(sourcePath)
	if err != nil {
		return "", err
	}
	defer source.Close()
	target, err := os.OpenFile(partial, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(partial)
		}
	}()
	if _, err = io.Copy(target, source); err != nil {
		_ = target.Close()
		return "", err
	}
	if err = target.Sync(); err != nil {
		_ = target.Close()
		return "", err
	}
	if err = target.Close(); err != nil {
		return "", err
	}
	if err = os.Rename(partial, destination); err != nil {
		return "", err
	}
	committed = true
	return key, nil
}

func spreadsheetValue(value any) any {
	if text, ok := value.(string); ok {
		return safeSpreadsheetString(text)
	}
	return value
}

func isSupportedExportFormat(format string) bool {
	return format == model.ExportFormatCSV || format == model.ExportFormatXLSX || format == model.ExportFormatXLSXSheets || format == model.ExportFormatPDF
}

func safeSpreadsheetString(value string) string {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + value
	}
	return value
}

var invalidFileChars = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]`)

func safeFileName(value string) string {
	value = strings.TrimSpace(invalidFileChars.ReplaceAllString(value, "_"))
	if value == "" {
		return "report"
	}
	if len([]rune(value)) > 80 {
		value = string([]rune(value)[:80])
	}
	return value
}

func uniqueSheetName(f *excelize.File, value string, index int) string {
	name := strings.Trim(safeFileName(value), "'")
	if name == "" {
		name = fmt.Sprintf("报表%d", index+1)
	}
	if runes := []rune(name); len(runes) > 31 {
		name = string(runes[:31])
	}
	existing := make(map[string]bool)
	for _, sheet := range f.GetSheetList() {
		existing[sheet] = true
	}
	base := name
	for suffix := 2; existing[name]; suffix++ {
		tail := fmt.Sprintf("_%d", suffix)
		allowed := 31 - len([]rune(tail))
		prefix := []rune(base)
		if len(prefix) > allowed {
			prefix = prefix[:allowed]
		}
		name = string(prefix) + tail
	}
	return name
}

func findChromium() (string, error) {
	if configured := strings.TrimSpace(os.Getenv("REPORT_CHROMIUM_PATH")); configured != "" {
		if _, err := os.Stat(configured); err == nil {
			return configured, nil
		}
	}
	for _, candidate := range chromiumCandidates() {
		if filepath.IsAbs(candidate) {
			if _, err := os.Stat(candidate); err == nil {
				return candidate, nil
			}
			continue
		}
		if path, err := exec.LookPath(candidate); err == nil {
			return path, nil
		}
	}
	return "", errors.New("未找到 Chromium，请安装 Chrome/Chromium 或配置 REPORT_CHROMIUM_PATH")
}

func chromiumCandidates() []string {
	candidates := []string{
		"google-chrome",
		"chromium",
		"chromium-browser",
		"chrome.exe",
		"msedge.exe",
		"chrome",
		"msedge",
		`/Applications/Google Chrome.app/Contents/MacOS/Google Chrome`,
		`/usr/bin/google-chrome`,
		`/usr/bin/chromium`,
	}
	for _, root := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
		if root == "" {
			continue
		}
		candidates = append(candidates,
			filepath.Join(root, "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe"),
		)
	}
	return uniqueStrings(candidates)
}

func localFileURL(filePath string) string {
	normalized := strings.ReplaceAll(filePath, `\`, "/")
	if len(normalized) >= 2 && normalized[1] == ':' {
		normalized = "/" + strings.TrimLeft(normalized, "/")
	}
	return (&url.URL{Scheme: "file", Path: normalized}).String()
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

// CheckPDFRuntime reports a deployment problem at startup while allowing non-PDF exports to run.
func CheckPDFRuntime(ctx context.Context) {
	chromium, err := findChromium()
	if err != nil {
		logger.WithCtx(ctx).Mod("report").Err(err).Warn("报表 PDF 导出不可用")
		return
	}
	logger.WithCtx(ctx).Mod("report").Field("chromium", chromium).Info("报表 PDF 运行环境检查通过")
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func truncateString(value string, limit int) string {
	if len(value) <= limit {
		return value
	}
	return value[:limit]
}
