package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aws/aws-sdk-go-v2/aws"
	awsConfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/huaweicloud/huaweicloud-sdk-go-obs/obs"
	"github.com/kumo-group/koauth/core/global"
	"github.com/kumo-group/koauth/plugin/report/model"
	"github.com/minio/minio-go/v7"
	minioCredentials "github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
	"github.com/qiniu/go-sdk/v7/storage"
	"github.com/tencentyun/cos-go-sdk-v5"
)

// OpenFile opens a report artifact without extending the framework storage interface.
func OpenFile(ctx context.Context, artifact model.Artifact) (io.ReadCloser, error) {
	if ArtifactUsesLocalStorage(artifact) {
		return openLocalArtifactFile(artifact)
	}
	return openRemoteArtifactFile(ctx, artifact)
}

func openLocalArtifactFile(artifact model.Artifact) (io.ReadCloser, error) {
	path, err := ArtifactLocalPath(artifact)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("report artifact is not a regular file")
	}
	if artifact.Size > 0 && info.Size() != artifact.Size {
		return nil, errors.New("report artifact size is inconsistent")
	}
	return os.Open(path)
}

func openRemoteArtifactFile(ctx context.Context, artifact model.Artifact) (io.ReadCloser, error) {
	switch strings.ToLower(strings.TrimSpace(global.KMA_CONFIG.System.OssType)) {
	case "aliyun-oss":
		return openAliyunArtifact(artifact.StorageKey)
	case "aws-s3":
		return openS3Artifact(ctx, artifact.StorageKey, global.KMA_CONFIG.AwsS3.Bucket, global.KMA_CONFIG.AwsS3.PathPrefix, newArtifactS3Client)
	case "cloudflare-r2":
		return openS3Artifact(ctx, artifact.StorageKey, global.KMA_CONFIG.CloudflareR2.Bucket, global.KMA_CONFIG.CloudflareR2.Path, newArtifactR2Client)
	case "huawei-obs":
		return openOBSArtifact(artifact.StorageKey)
	case "minio":
		return openMinioArtifact(ctx, artifact.StorageKey)
	case "qiniu":
		return openQiniuArtifact(ctx, artifact.StorageKey)
	case "tencent-cos":
		return openCOSArtifact(ctx, artifact.StorageKey)
	default:
		return openArtifactURL(ctx, artifact.StorageURL)
	}
}

func openAliyunArtifact(key string) (io.ReadCloser, error) {
	config := global.KMA_CONFIG.AliyunOSS
	client, err := oss.New(config.Endpoint, config.AccessKeyId, config.AccessKeySecret)
	if err != nil {
		return nil, err
	}
	bucket, err := client.Bucket(config.BucketName)
	if err != nil {
		return nil, err
	}
	return bucket.GetObject(key)
}

func openS3Artifact(ctx context.Context, key, bucket, pathPrefix string, newClient func(context.Context) (*s3.Client, error)) (io.ReadCloser, error) {
	client, err := newClient(ctx)
	if err != nil {
		return nil, err
	}
	fullKey := key
	prefix := strings.Trim(pathPrefix, "/")
	if prefix != "" && !strings.HasPrefix(key, prefix+"/") {
		fullKey = prefix + "/" + key
	}
	output, err := client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(fullKey),
	})
	if err != nil {
		return nil, err
	}
	return output.Body, nil
}

func newArtifactS3Client(ctx context.Context) (*s3.Client, error) {
	config := global.KMA_CONFIG.AwsS3
	awsCfg, err := awsConfig.LoadDefaultConfig(ctx,
		awsConfig.WithRegion(config.Region),
		awsConfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(config.SecretID, config.SecretKey, "")),
	)
	if err != nil {
		return nil, err
	}
	return s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		if config.Endpoint != "" {
			endpoint := config.Endpoint
			if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
				if config.DisableSSL {
					endpoint = "http://" + endpoint
				} else {
					endpoint = "https://" + endpoint
				}
			}
			options.BaseEndpoint = aws.String(endpoint)
		}
		options.UsePathStyle = config.S3ForcePathStyle
	}), nil
}

func newArtifactR2Client(ctx context.Context) (*s3.Client, error) {
	config := global.KMA_CONFIG.CloudflareR2
	awsCfg, err := awsConfig.LoadDefaultConfig(ctx,
		awsConfig.WithRegion("auto"),
		awsConfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(config.AccessKeyID, config.SecretAccessKey, "")),
	)
	if err != nil {
		return nil, err
	}
	return s3.NewFromConfig(awsCfg, func(options *s3.Options) {
		options.BaseEndpoint = aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", config.AccountID))
	}), nil
}

func openMinioArtifact(ctx context.Context, key string) (io.ReadCloser, error) {
	config := global.KMA_CONFIG.Minio
	endpoint := strings.TrimPrefix(strings.TrimPrefix(config.Endpoint, "https://"), "http://")
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  minioCredentials.NewStaticV4(config.AccessKeyId, config.AccessKeySecret, ""),
		Secure: config.UseSSL,
	})
	if err != nil {
		return nil, err
	}
	if _, err = client.StatObject(ctx, config.BucketName, key, minio.StatObjectOptions{}); err != nil {
		return nil, err
	}
	return client.GetObject(ctx, config.BucketName, key, minio.GetObjectOptions{})
}

func openOBSArtifact(key string) (io.ReadCloser, error) {
	config := global.KMA_CONFIG.HuaWeiObs
	client, err := obs.New(config.AccessKey, config.SecretKey, config.Endpoint)
	if err != nil {
		return nil, err
	}
	output, err := client.GetObject(&obs.GetObjectInput{
		GetObjectMetadataInput: obs.GetObjectMetadataInput{
			Bucket: config.Bucket,
			Key:    key,
		},
	})
	if err != nil {
		return nil, err
	}
	return output.Body, nil
}

func openQiniuArtifact(ctx context.Context, key string) (io.ReadCloser, error) {
	config := global.KMA_CONFIG.Qiniu
	mac := qbox.NewMac(config.AccessKey, config.SecretKey)
	privateURL := storage.MakePrivateURL(mac, config.ImgPath, key, time.Now().Add(5*time.Minute).Unix())
	return openArtifactURL(ctx, privateURL)
}

func openCOSArtifact(ctx context.Context, key string) (io.ReadCloser, error) {
	config := global.KMA_CONFIG.TencentCOS
	bucketURL, err := url.Parse("https://" + config.Bucket + ".cos." + config.Region + ".myqcloud.com")
	if err != nil {
		return nil, err
	}
	client := cos.NewClient(&cos.BaseURL{BucketURL: bucketURL}, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  config.SecretID,
			SecretKey: config.SecretKey,
		},
	})
	response, err := client.Object.Get(ctx, config.PathPrefix+"/"+key, nil)
	if err != nil {
		return nil, err
	}
	return response.Body, nil
}

func openArtifactURL(ctx context.Context, rawURL string) (io.ReadCloser, error) {
	storageURL, err := url.ParseRequestURI(rawURL)
	if err != nil || storageURL.Host == "" || (storageURL.Scheme != "http" && storageURL.Scheme != "https") {
		return nil, errors.New("invalid report artifact storage URL")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, storageURL.String(), nil)
	if err != nil {
		return nil, err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		response.Body.Close()
		return nil, fmt.Errorf("report artifact download failed with status %d", response.StatusCode)
	}
	return response.Body, nil
}
