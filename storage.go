package aliyunstorage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
	"github.com/lianglong/storage"
)

const (
	AliyunDriverName = "aliyun"
	DefaultEndpoint  = "oss-cn-hangzhou.aliyuncs.com"

	// Endpoint 后缀
	InternalSuffix = "-internal" // 内网访问后缀
	AccelerateSuffix = "-accelerate" // 传输加速后缀
)

// aliyunStorage 阿里云OSS存储实现
type aliyunStorage struct {
	client *oss.Client
	config storage.Config
}

func init() {
	storage.Register(AliyunDriverName, NewAliyunStorage)
}

// NewAliyunStorage 创建阿里云OSS存储实例
func NewAliyunStorage(config storage.Config) (storage.Storage, error) {
	// 验证必需参数
	if config.AccessKeyID == "" {
		return nil, fmt.Errorf("aliyun storage: access_key_id is required")
	}
	if config.AccessKeySecret == "" {
		return nil, fmt.Errorf("aliyun storage: access_key_secret is required")
	}
	if config.Bucket == "" {
		return nil, fmt.Errorf("aliyun storage: bucket is required")
	}

	// 设置endpoint
	endpoint := config.Endpoint
	if endpoint == "" {
		// 根据region生成endpoint
		if config.Region != "" {
			endpoint = generateEndpoint(config.Region, config.Extra)
		} else {
			endpoint = DefaultEndpoint
		}
	}

	// 创建配置
	cfg := oss.NewConfig()

	// 设置 endpoint
	cfg.WithEndpoint(endpoint)

	// 设置 region
	if config.Region != "" {
		cfg.WithRegion(config.Region)
	}

	// 设置凭证
	credProvider := credentials.NewStaticCredentialsProvider(config.AccessKeyID, config.AccessKeySecret)
	cfg.WithCredentialsProvider(credProvider)

	// 设置超时
	if config.Timeout > 0 {
		cfg.WithConnectTimeout(config.Timeout)
		cfg.WithReadWriteTimeout(config.Timeout)
	}

	// 设置是否使用HTTPS
	if !config.UseSSL {
		cfg.WithDisableSSL(true)
	}

	// 设置路径风格
	if config.PathStyle {
		cfg.WithUsePathStyle(true)
	}

	// 读取Extra配置
	if config.Extra != nil {
		// 是否使用CNAME
		if useCname, ok := config.Extra["use_cname"].(bool); ok {
			cfg.WithUseCName(useCname)
		}
		// 是否禁用CRC校验
		if disableCRC, ok := config.Extra["disable_crc"].(bool); ok {
			if disableCRC {
				cfg.WithDisableUploadCRC64Check(true)
				cfg.WithDisableDownloadCRC64Check(true)
			}
		}
		// 是否使用内网 Endpoint（SDK v2 原生支持）
		if useInternal, ok := config.Extra["use_internal"].(bool); ok && useInternal {
			cfg.WithUseInternalEndpoint(true)
		}
		// 是否使用传输加速 Endpoint（SDK v2 原生支持）
		if useAccelerate, ok := config.Extra["use_accelerate"].(bool); ok && useAccelerate {
			cfg.WithUseAccelerateEndpoint(true)
		}
		// 是否使用双栈 Endpoint（SDK v2 原生支持）
		if useDualStack, ok := config.Extra["use_dual_stack"].(bool); ok && useDualStack {
			cfg.WithUseDualStackEndpoint(true)
		}
	}

	// 创建客户端
	client := oss.NewClient(cfg)

	return &aliyunStorage{
		client: client,
		config: config,
	}, nil
}

// PutObject 上传对象
func (s *aliyunStorage) PutObject(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
	if key == "" {
		return storage.ErrInvalidKey
	}

	request := &oss.PutObjectRequest{
		Bucket: oss.Ptr(s.config.Bucket),
		Key:    oss.Ptr(key),
		Body:   reader,
	}

	// 设置Content-Type
	if contentType != "" {
		request.ContentType = oss.Ptr(contentType)
	}

	// 设置Content-Length
	if size > 0 {
		request.ContentLength = oss.Ptr(size)
	}

	// 上传对象
	_, err := s.client.PutObject(ctx, request)
	if err != nil {
		return fmt.Errorf("aliyun storage: put object failed: %w", err)
	}

	return nil
}

// GetObject 获取对象
func (s *aliyunStorage) GetObject(ctx context.Context, key string) (io.ReadCloser, error) {
	if key == "" {
		return nil, storage.ErrInvalidKey
	}

	request := &oss.GetObjectRequest{
		Bucket: oss.Ptr(s.config.Bucket),
		Key:    oss.Ptr(key),
	}

	result, err := s.client.GetObject(ctx, request)
	if err != nil {
		if s.isNotFoundError(err) {
			return nil, storage.ErrObjectNotFound
		}
		return nil, fmt.Errorf("aliyun storage: get object failed: %w", err)
	}

	return result.Body, nil
}

// DeleteObject 删除对象
func (s *aliyunStorage) DeleteObject(ctx context.Context, key string) error {
	if key == "" {
		return storage.ErrInvalidKey
	}

	request := &oss.DeleteObjectRequest{
		Bucket: oss.Ptr(s.config.Bucket),
		Key:    oss.Ptr(key),
	}

	_, err := s.client.DeleteObject(ctx, request)
	if err != nil {
		return fmt.Errorf("aliyun storage: delete object failed: %w", err)
	}

	return nil
}

// DeleteObjects 批量删除对象
func (s *aliyunStorage) DeleteObjects(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}

	// 转换为 DeleteObject 列表
	objects := make([]oss.DeleteObject, 0, len(keys))
	for _, key := range keys {
		objects = append(objects, oss.DeleteObject{
			Key: oss.Ptr(key),
		})
	}

	request := &oss.DeleteMultipleObjectsRequest{
		Bucket:  oss.Ptr(s.config.Bucket),
		Objects: objects,
		Quiet:   true,
	}

	_, err := s.client.DeleteMultipleObjects(ctx, request)
	if err != nil {
		return fmt.Errorf("aliyun storage: delete objects failed: %w", err)
	}

	return nil
}

// ObjectExists 检查对象是否存在
func (s *aliyunStorage) ObjectExists(ctx context.Context, key string) (bool, error) {
	if key == "" {
		return false, storage.ErrInvalidKey
	}

	request := &oss.HeadObjectRequest{
		Bucket: oss.Ptr(s.config.Bucket),
		Key:    oss.Ptr(key),
	}

	_, err := s.client.HeadObject(ctx, request)
	if err != nil {
		if s.isNotFoundError(err) {
			return false, nil
		}
		return false, fmt.Errorf("aliyun storage: check object exists failed: %w", err)
	}

	return true, nil
}

// GetObjectInfo 获取对象信息
func (s *aliyunStorage) GetObjectInfo(ctx context.Context, key string) (*storage.ObjectInfo, error) {
	if key == "" {
		return nil, storage.ErrInvalidKey
	}

	request := &oss.HeadObjectRequest{
		Bucket: oss.Ptr(s.config.Bucket),
		Key:    oss.Ptr(key),
	}

	result, err := s.client.HeadObject(ctx, request)
	if err != nil {
		if s.isNotFoundError(err) {
			return nil, storage.ErrObjectNotFound
		}
		return nil, fmt.Errorf("aliyun storage: get object info failed: %w", err)
	}

	info := &storage.ObjectInfo{
		Key:      key,
		Size:     result.ContentLength,
		Metadata: make(map[string]string),
	}

	// 设置Content-Type
	if result.ContentType != nil {
		info.ContentType = *result.ContentType
	}

	// 设置最后修改时间
	if result.LastModified != nil {
		info.LastModified = *result.LastModified
	}

	// 设置ETag
	if result.ETag != nil {
		info.ETag = strings.Trim(*result.ETag, "\"")
	}

	// 设置存储类型
	if result.StorageClass != nil {
		info.StorageClass = *result.StorageClass
	}

	// 提取自定义元数据
	if result.Metadata != nil {
		for k, v := range result.Metadata {
			info.Metadata[k] = v
		}
	}

	return info, nil
}

// ListObjects 列出对象
func (s *aliyunStorage) ListObjects(ctx context.Context, prefix, marker string, maxKeys int) (*storage.ObjectList, error) {
	request := &oss.ListObjectsRequest{
		Bucket: oss.Ptr(s.config.Bucket),
	}

	if prefix != "" {
		request.Prefix = oss.Ptr(prefix)
	}

	if marker != "" {
		request.Marker = oss.Ptr(marker)
	}

	if maxKeys > 0 {
		request.MaxKeys = int32(maxKeys)
	}

	// 列出对象
	result, err := s.client.ListObjects(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("aliyun storage: list objects failed: %w", err)
	}

	// 转换结果
	list := &storage.ObjectList{
		Objects:     make([]*storage.ObjectInfo, 0),
		Prefixes:    make([]string, 0),
		IsTruncated: result.IsTruncated,
		NextMarker:  "",
	}

	if result.NextMarker != nil {
		list.NextMarker = *result.NextMarker
	}

	// 转换对象列表
	for _, obj := range result.Contents {
		info := &storage.ObjectInfo{}

		if obj.Key != nil {
			info.Key = *obj.Key
		}

		info.Size = obj.Size

		if obj.Type != nil {
			info.ContentType = *obj.Type
		}

		if obj.LastModified != nil {
			info.LastModified = *obj.LastModified
		}

		if obj.ETag != nil {
			info.ETag = strings.Trim(*obj.ETag, "\"")
		}

		if obj.StorageClass != nil {
			info.StorageClass = *obj.StorageClass
		}

		list.Objects = append(list.Objects, info)
	}

	// 转换公共前缀
	for _, cp := range result.CommonPrefixes {
		if cp.Prefix != nil {
			list.Prefixes = append(list.Prefixes, *cp.Prefix)
		}
	}

	return list, nil
}

// CopyObject 复制对象
func (s *aliyunStorage) CopyObject(ctx context.Context, srcKey, dstKey string) error {
	if srcKey == "" || dstKey == "" {
		return storage.ErrInvalidKey
	}

	// 构建源对象路径
	srcPath := fmt.Sprintf("/%s/%s", s.config.Bucket, srcKey)

	request := &oss.CopyObjectRequest{
		Bucket:    oss.Ptr(s.config.Bucket),
		Key:       oss.Ptr(dstKey),
		SourceKey: oss.Ptr(srcPath),
	}

	_, err := s.client.CopyObject(ctx, request)
	if err != nil {
		if s.isNotFoundError(err) {
			return storage.ErrObjectNotFound
		}
		return fmt.Errorf("aliyun storage: copy object failed: %w", err)
	}

	return nil
}

// GetSignedURL 获取签名URL
func (s *aliyunStorage) GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	if key == "" {
		return "", storage.ErrInvalidKey
	}

	request := &oss.GetObjectRequest{
		Bucket: oss.Ptr(s.config.Bucket),
		Key:    oss.Ptr(key),
	}

	// 生成签名URL
	result, err := s.client.Presign(ctx, request, oss.PresignExpires(expires))
	if err != nil {
		return "", fmt.Errorf("aliyun storage: generate signed url failed: %w", err)
	}

	return result.URL, nil
}

// GetPublicURL 获取公共访问URL
func (s *aliyunStorage) GetPublicURL(key string) string {
	// 构建公共URL
	endpoint := s.config.Endpoint
	if endpoint == "" {
		if s.config.Region != "" {
			endpoint = fmt.Sprintf("oss-%s.aliyuncs.com", s.config.Region)
		} else {
			endpoint = DefaultEndpoint
		}
	}

	protocol := "http"
	if s.config.UseSSL {
		protocol = "https"
	}

	// 虚拟主机风格: https://bucket.endpoint/key
	// 路径风格: https://endpoint/bucket/key
	if s.config.PathStyle {
		return fmt.Sprintf("%s://%s/%s/%s", protocol, endpoint, s.config.Bucket, key)
	}

	return fmt.Sprintf("%s://%s.%s/%s", protocol, s.config.Bucket, endpoint, key)
}

// isNotFoundError 检查是否为对象不存在错误
func (s *aliyunStorage) isNotFoundError(err error) bool {
	if err == nil {
		return false
	}

	// 检查是否为 ServiceError
	var serviceErr *oss.ServiceError
	if ok := errors.As(err, &serviceErr); ok {
		return serviceErr.StatusCode == 404 || serviceErr.Code == "NoSuchKey"
	}

	// 向后兼容：检查错误消息
	errMsg := err.Error()
	return strings.Contains(errMsg, "NoSuchKey") ||
		strings.Contains(errMsg, "404") ||
		strings.Contains(errMsg, "not found")
}

// generateEndpoint 生成 endpoint（用于向后兼容和文档说明）
// 注意：SDK v2 支持通过 WithUseInternalEndpoint/WithUseAccelerateEndpoint 自动处理
// 此函数主要用于未设置这些选项时的手动 endpoint 生成
func generateEndpoint(region string, extra map[string]interface{}) string {
	base := fmt.Sprintf("oss-%s", region)

	// 检查是否手动指定了特殊 endpoint
	if extra != nil {
		// 手动构建内网 endpoint（不推荐，建议使用 use_internal）
		if useInternal, ok := extra["use_internal"].(bool); ok && useInternal {
			return base + InternalSuffix + ".aliyuncs.com"
		}
		// 手动构建加速 endpoint（不推荐，建议使用 use_accelerate）
		if useAccelerate, ok := extra["use_accelerate"].(bool); ok && useAccelerate {
			return "oss" + AccelerateSuffix + ".aliyuncs.com"
		}
	}

	return base + ".aliyuncs.com"
}

