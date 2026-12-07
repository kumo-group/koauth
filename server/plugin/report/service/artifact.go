package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/core/logger"
	reportConfig "github.com/kumo-group/koauth/plugin/report/config"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/kumo-group/koauth/plugin/report/plugin"
	"github.com/kumo-group/koauth/utils/datascope"
	"github.com/kumo-group/koauth/utils/upload"
)

func isLocalArtifactStorage() bool {
	storageType := strings.ToLower(strings.TrimSpace(global.KMA_CONFIG.System.OssType))
	return storageType == "" || storageType == "local"
}

func artifactLocalRoot(value reportConfig.Config) string {
	return filepath.Clean(value.WithDefaults().ArtifactLocalPath)
}

// CheckArtifactStorage rejects local report storage placed under the public upload directory.
func CheckArtifactStorage(ctx context.Context) error {
	return checkArtifactStorageConfig(ctx, plugin.GetConfig(), true)
}

func checkArtifactStorageConfig(ctx context.Context, value reportConfig.Config, logSuccess bool) error {
	if !isLocalArtifactStorage() {
		return nil
	}
	privateRoot, err := filepath.Abs(artifactLocalRoot(value))
	if err != nil {
		return fmt.Errorf("resolve private report artifact directory: %w", err)
	}
	if err = os.MkdirAll(privateRoot, 0o750); err != nil {
		return fmt.Errorf("create private report artifact directory: %w", err)
	}
	privateRoot, err = filepath.EvalSymlinks(privateRoot)
	if err != nil {
		return fmt.Errorf("resolve private report artifact directory links: %w", err)
	}
	publicRoot, err := filepath.Abs(filepath.Clean(global.KMA_CONFIG.Local.StorePath))
	if err != nil {
		return fmt.Errorf("resolve public upload directory: %w", err)
	}
	if resolvedPublicRoot, resolveErr := filepath.EvalSymlinks(publicRoot); resolveErr == nil {
		publicRoot = resolvedPublicRoot
	}
	relative, err := filepath.Rel(publicRoot, privateRoot)
	if err != nil {
		return fmt.Errorf("compare report and public upload directories: %w", err)
	}
	if relative == "." || (relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator))) {
		return errors.New("report artifact directory must be outside the public upload directory")
	}
	if err = os.Chmod(privateRoot, 0o750); err != nil {
		return fmt.Errorf("secure private report artifact directory: %w", err)
	}
	if logSuccess {
		logger.WithCtx(ctx).Mod("report").Field("path", privateRoot).Info("报表私有产物目录检查通过")
	}
	return nil
}

// LocalArtifactPath returns a validated path inside the private report artifact directory.
func LocalArtifactPath(key string) (string, error) {
	return LocalArtifactPathAt(plugin.GetConfig().ArtifactLocalPath, key)
}

// LocalArtifactPathAt returns a validated path inside a specific private artifact root.
func LocalArtifactPathAt(root, key string) (string, error) {
	if key == "" || filepath.Base(key) != key || strings.ContainsAny(key, `/\\`) {
		return "", errors.New("invalid report artifact key")
	}
	return filepath.Join(filepath.Clean(root), key), nil
}

// ArtifactUsesLocalStorage reports whether an artifact is stored in a private local directory.
func ArtifactUsesLocalStorage(artifact model.Artifact) bool {
	return artifact.StorageRoot != "" || isLocalArtifactStorage()
}

// ArtifactLocalPath returns the persisted local path for an artifact.
func ArtifactLocalPath(artifact model.Artifact) (string, error) {
	root := artifact.StorageRoot
	if root == "" {
		root = plugin.GetConfig().ArtifactLocalPath
	}
	return LocalArtifactPathAt(root, artifact.StorageKey)
}

func deleteArtifactObject(ctx context.Context, artifact model.Artifact) error {
	if !ArtifactUsesLocalStorage(artifact) {
		return upload.NewOss().DeleteFile(ctx, artifact.StorageKey)
	}
	path, err := ArtifactLocalPath(artifact)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

func storageObjectMissing(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	for _, marker := range []string{"不存在", "not found", "no such file", "no such key", "nosuchkey", "status code: 404", "statuscode=404"} {
		if strings.Contains(message, marker) {
			return true
		}
	}
	return false
}

func deleteArtifactObjects(ctx context.Context, artifacts []model.Artifact) {
	if len(artifacts) == 0 {
		return
	}
	ids := make([]uint, 0, len(artifacts))
	for _, artifact := range artifacts {
		if err := deleteArtifactObject(ctx, artifact); err != nil && !storageObjectMissing(err) {
			logger.WithCtx(ctx).Mod("report").Err(err).Field("storage_key", artifact.StorageKey).Error("删除报表产物失败，等待清理任务重试")
			continue
		}
		ids = append(ids, artifact.ID)
	}
	if len(ids) == 0 || global.KMA_DB == nil {
		return
	}
	if err := global.KMA_DB.WithContext(datascope.WithSystem(ctx)).Unscoped().Where("id IN ?", ids).Delete(&model.Artifact{}).Error; err != nil {
		logger.WithCtx(ctx).Mod("report").Err(err).Error("清理报表产物记录失败")
	}
}
