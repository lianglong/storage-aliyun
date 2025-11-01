package aliyunstorage

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/lianglong/storage"
)

// 测试配置 - 使用环境变量或测试配置
var testConfig = storage.Config{
	AccessKeyID:     "test-access-key-id",
	AccessKeySecret: "test-access-key-secret",
	Bucket:          "test-bucket",
	Region:          "cn-hangzhou",
	UseSSL:          true,
}

func TestNewAliyunStorage(t *testing.T) {
	tests := []struct {
		name    string
		config  storage.Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "Valid config",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
				Region:          "cn-hangzhou",
			},
			wantErr: false,
		},
		{
			name: "Missing AccessKeyID",
			config: storage.Config{
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
			},
			wantErr: true,
			errMsg:  "access_key_id is required",
		},
		{
			name: "Missing AccessKeySecret",
			config: storage.Config{
				AccessKeyID: "test-key",
				Bucket:      "test-bucket",
			},
			wantErr: true,
			errMsg:  "access_key_secret is required",
		},
		{
			name: "Missing Bucket",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
			},
			wantErr: true,
			errMsg:  "bucket is required",
		},
		{
			name: "With custom endpoint",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
				Endpoint:        "oss-cn-beijing.aliyuncs.com",
			},
			wantErr: false,
		},
		{
			name: "With timeout",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
				Region:          "cn-hangzhou",
				Timeout:         30 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "With PathStyle",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
				Region:          "cn-hangzhou",
				PathStyle:       true,
			},
			wantErr: false,
		},
		{
			name: "With Extra config - use_cname",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
				Region:          "cn-hangzhou",
				Extra: map[string]interface{}{
					"use_cname": true,
				},
			},
			wantErr: false,
		},
		{
			name: "With Extra config - disable_crc",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
				Region:          "cn-hangzhou",
				Extra: map[string]interface{}{
					"disable_crc": true,
				},
			},
			wantErr: false,
		},
		{
			name: "With Extra config - use_internal",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
				Region:          "cn-hangzhou",
				Extra: map[string]interface{}{
					"use_internal": true,
				},
			},
			wantErr: false,
		},
		{
			name: "With Extra config - use_accelerate",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
				Region:          "cn-hangzhou",
				Extra: map[string]interface{}{
					"use_accelerate": true,
				},
			},
			wantErr: false,
		},
		{
			name: "With Extra config - use_dual_stack",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "test-bucket",
				Region:          "cn-hangzhou",
				Extra: map[string]interface{}{
					"use_dual_stack": true,
				},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewAliyunStorage(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewAliyunStorage() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && err != nil {
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("NewAliyunStorage() error = %v, want error containing %v", err, tt.errMsg)
				}
				return
			}
			if got == nil {
				t.Error("NewAliyunStorage() returned nil storage")
			}
		})
	}
}

func TestAliyunStorage_GetPublicURL(t *testing.T) {
	tests := []struct {
		name     string
		config   storage.Config
		key      string
		expected string
	}{
		{
			name: "Virtual hosted style with default endpoint",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "my-bucket",
				UseSSL:          true,
			},
			key:      "test/file.txt",
			expected: "https://my-bucket.oss-cn-hangzhou.aliyuncs.com/test/file.txt",
		},
		{
			name: "Virtual hosted style with region",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "my-bucket",
				Region:          "cn-beijing",
				UseSSL:          true,
			},
			key:      "test/file.txt",
			expected: "https://my-bucket.oss-cn-beijing.aliyuncs.com/test/file.txt",
		},
		{
			name: "Path style",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "my-bucket",
				Region:          "cn-beijing",
				UseSSL:          true,
				PathStyle:       true,
			},
			key:      "test/file.txt",
			expected: "https://oss-cn-beijing.aliyuncs.com/my-bucket/test/file.txt",
		},
		{
			name: "Without SSL",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "my-bucket",
				Region:          "cn-beijing",
				UseSSL:          false,
			},
			key:      "test/file.txt",
			expected: "http://my-bucket.oss-cn-beijing.aliyuncs.com/test/file.txt",
		},
		{
			name: "Custom endpoint",
			config: storage.Config{
				AccessKeyID:     "test-key",
				AccessKeySecret: "test-secret",
				Bucket:          "my-bucket",
				Endpoint:        "custom.oss.com",
				UseSSL:          true,
			},
			key:      "file.txt",
			expected: "https://my-bucket.custom.oss.com/file.txt",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewAliyunStorage(tt.config)
			if err != nil {
				t.Fatalf("Failed to create storage: %v", err)
			}
			got := s.GetPublicURL(tt.key)
			if got != tt.expected {
				t.Errorf("GetPublicURL() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestAliyunStorage_isNotFoundError(t *testing.T) {
	s := &aliyunStorage{}

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "Nil error",
			err:  nil,
			want: false,
		},
		{
			name: "Error with NoSuchKey",
			err:  &mockServiceError{statusCode: 404, code: "NoSuchKey"},
			want: true,
		},
		{
			name: "Error with 404 status",
			err:  &mockServiceError{statusCode: 404, code: "NotFound"},
			want: true,
		},
		{
			name: "Error message contains NoSuchKey",
			err:  mockError("NoSuchKey: The specified key does not exist"),
			want: true,
		},
		{
			name: "Error message contains 404",
			err:  mockError("404 not found"),
			want: true,
		},
		{
			name: "Other error",
			err:  mockError("some other error"),
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := s.isNotFoundError(tt.err); got != tt.want {
				t.Errorf("isNotFoundError() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDriverRegistration(t *testing.T) {
	// 验证驱动已注册
	config := testConfig
	config.Driver = AliyunDriverName

	s, err := storage.New(config)
	if err != nil {
		t.Fatalf("Driver not registered: %v", err)
	}
	if s == nil {
		t.Error("Expected non-nil storage instance")
	}
}

func TestInvalidKeyErrors(t *testing.T) {
	s, err := NewAliyunStorage(testConfig)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}

	ctx := context.Background()

	t.Run("PutObject with empty key", func(t *testing.T) {
		err := s.PutObject(ctx, "", strings.NewReader("test"), 4, "text/plain")
		if err != storage.ErrInvalidKey {
			t.Errorf("Expected ErrInvalidKey, got %v", err)
		}
	})

	t.Run("GetObject with empty key", func(t *testing.T) {
		_, err := s.GetObject(ctx, "")
		if err != storage.ErrInvalidKey {
			t.Errorf("Expected ErrInvalidKey, got %v", err)
		}
	})

	t.Run("DeleteObject with empty key", func(t *testing.T) {
		err := s.DeleteObject(ctx, "")
		if err != storage.ErrInvalidKey {
			t.Errorf("Expected ErrInvalidKey, got %v", err)
		}
	})

	t.Run("ObjectExists with empty key", func(t *testing.T) {
		_, err := s.ObjectExists(ctx, "")
		if err != storage.ErrInvalidKey {
			t.Errorf("Expected ErrInvalidKey, got %v", err)
		}
	})

	t.Run("GetObjectInfo with empty key", func(t *testing.T) {
		_, err := s.GetObjectInfo(ctx, "")
		if err != storage.ErrInvalidKey {
			t.Errorf("Expected ErrInvalidKey, got %v", err)
		}
	})

	t.Run("CopyObject with empty src key", func(t *testing.T) {
		err := s.CopyObject(ctx, "", "dst")
		if err != storage.ErrInvalidKey {
			t.Errorf("Expected ErrInvalidKey, got %v", err)
		}
	})

	t.Run("CopyObject with empty dst key", func(t *testing.T) {
		err := s.CopyObject(ctx, "src", "")
		if err != storage.ErrInvalidKey {
			t.Errorf("Expected ErrInvalidKey, got %v", err)
		}
	})

	t.Run("GetSignedURL with empty key", func(t *testing.T) {
		_, err := s.GetSignedURL(ctx, "", time.Hour)
		if err != storage.ErrInvalidKey {
			t.Errorf("Expected ErrInvalidKey, got %v", err)
		}
	})
}

func TestDeleteObjectsEmpty(t *testing.T) {
	s, err := NewAliyunStorage(testConfig)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}

	ctx := context.Background()

	// 删除空列表应该不报错
	err = s.DeleteObjects(ctx, []string{})
	if err != nil {
		t.Errorf("DeleteObjects with empty list should not error, got %v", err)
	}

	err = s.DeleteObjects(ctx, nil)
	if err != nil {
		t.Errorf("DeleteObjects with nil list should not error, got %v", err)
	}
}

// Mock types for testing

type mockServiceError struct {
	statusCode int
	code       string
	message    string
}

func (e *mockServiceError) Error() string {
	return e.message
}

func (e *mockServiceError) StatusCode() int {
	return e.statusCode
}

func (e *mockServiceError) Code() string {
	return e.code
}

type mockError string

func (e mockError) Error() string {
	return string(e)
}

// Benchmark tests

func BenchmarkNewAliyunStorage(b *testing.B) {
	config := storage.Config{
		AccessKeyID:     "test-key",
		AccessKeySecret: "test-secret",
		Bucket:          "test-bucket",
		Region:          "cn-hangzhou",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = NewAliyunStorage(config)
	}
}

func BenchmarkGetPublicURL(b *testing.B) {
	s, err := NewAliyunStorage(testConfig)
	if err != nil {
		b.Fatalf("Failed to create storage: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = s.GetPublicURL("test/file.txt")
	}
}

// Example tests

func TestExampleNewAliyunStorage(t *testing.T) {
	config := storage.Config{
		AccessKeyID:     "",
		AccessKeySecret: "",
		Bucket:          "",
		Region:          "cn-guangzhou",
		UseSSL:          true,
		Timeout:         30 * time.Second,
	}

	s, err := NewAliyunStorage(config)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// Upload a file
	content := bytes.NewReader([]byte("Hello, OSS!"))
	err = s.PutObject(ctx, "test/hello.txt", content, 11, "text/plain")
	if err != nil {
		panic(err)
	}

	// Get public URL
	url := s.GetPublicURL("test/hello.txt")
	_ = url // Use the URL
}

func ExampleNewAliyunStorage_withCName() {
	config := storage.Config{
		AccessKeyID:     "your-access-key-id",
		AccessKeySecret: "your-access-key-secret",
		Bucket:          "your-bucket-name",
		Endpoint:        "your-custom-domain.com",
		Extra: map[string]interface{}{
			"use_cname": true,
		},
	}

	s, err := NewAliyunStorage(config)
	if err != nil {
		panic(err)
	}

	_ = s // Use the storage
}

func Example_listObjects() {
	s, err := NewAliyunStorage(testConfig)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// List objects with prefix
	result, err := s.ListObjects(ctx, "documents/", "", 100)
	if err != nil {
		panic(err)
	}

	for _, obj := range result.Objects {
		_ = obj.Key  // Process object
		_ = obj.Size // Get size
	}

	// Handle pagination
	if result.IsTruncated {
		nextResult, err := s.ListObjects(ctx, "documents/", result.NextMarker, 100)
		if err != nil {
			panic(err)
		}
		_ = nextResult
	}
}

func Example_signedURL() {
	s, err := NewAliyunStorage(testConfig)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// Generate a signed URL valid for 1 hour
	url, err := s.GetSignedURL(ctx, "private/document.pdf", 1*time.Hour)
	if err != nil {
		panic(err)
	}

	_ = url // Share this URL with users
}

func TestGenerateEndpoint(t *testing.T) {
	tests := []struct {
		name     string
		region   string
		extra    map[string]interface{}
		expected string
	}{
		{
			name:     "Public endpoint",
			region:   "cn-hangzhou",
			extra:    nil,
			expected: "oss-cn-hangzhou.aliyuncs.com",
		},
		{
			name:   "Internal endpoint",
			region: "cn-beijing",
			extra: map[string]interface{}{
				"use_internal": true,
			},
			expected: "oss-cn-beijing-internal.aliyuncs.com",
		},
		{
			name:   "Accelerate endpoint",
			region: "cn-shanghai",
			extra: map[string]interface{}{
				"use_accelerate": true,
			},
			expected: "oss-accelerate.aliyuncs.com",
		},
		{
			name:   "Public endpoint with false flags",
			region: "cn-shenzhen",
			extra: map[string]interface{}{
				"use_internal":   false,
				"use_accelerate": false,
			},
			expected: "oss-cn-shenzhen.aliyuncs.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateEndpoint(tt.region, tt.extra)
			if got != tt.expected {
				t.Errorf("generateEndpoint() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func Example_copyObject() {
	s, err := NewAliyunStorage(testConfig)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// Copy object within the same bucket
	err = s.CopyObject(ctx, "source/file.txt", "destination/file.txt")
	if err != nil {
		panic(err)
	}
}

func Example_batchDelete() {
	s, err := NewAliyunStorage(testConfig)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// Delete multiple objects at once
	keys := []string{
		"temp/file1.txt",
		"temp/file2.txt",
		"temp/file3.txt",
	}

	err = s.DeleteObjects(ctx, keys)
	if err != nil {
		panic(err)
	}
}

func Example_uploadWithMetadata() {
	s, err := NewAliyunStorage(testConfig)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// Upload file with custom content type
	content := bytes.NewReader([]byte(`{"name": "test"}`))
	err = s.PutObject(ctx, "data/config.json", content, 16, "application/json")
	if err != nil {
		panic(err)
	}

	// Get object info
	info, err := s.GetObjectInfo(ctx, "data/config.json")
	if err != nil {
		panic(err)
	}

	_ = info.ContentType  // "application/json"
	_ = info.Size         // 16
	_ = info.LastModified // timestamp
}

func Example_downloadObject() {
	s, err := NewAliyunStorage(testConfig)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// Download object
	reader, err := s.GetObject(ctx, "documents/report.pdf")
	if err != nil {
		panic(err)
	}
	defer reader.Close()

	// Read content
	data, err := io.ReadAll(reader)
	if err != nil {
		panic(err)
	}

	_ = data // Process the downloaded data
}

func Example_internalEndpoint() {
	// 在 ECS 上访问 OSS，使用内网 Endpoint 节省流量费用
	config := storage.Config{
		AccessKeyID:     "your-access-key-id",
		AccessKeySecret: "your-access-key-secret",
		Bucket:          "your-bucket-name",
		Region:          "cn-hangzhou",
		UseSSL:          true,
		Extra: map[string]interface{}{
			"use_internal": true, // 使用内网 Endpoint
		},
	}

	s, err := NewAliyunStorage(config)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// 上传文件（通过内网）
	content := strings.NewReader("Hello from ECS!")
	err = s.PutObject(ctx, "test/from-ecs.txt", content, 16, "text/plain")
	if err != nil {
		panic(err)
	}

	// 内网访问不收取流量费用
}

func Example_accelerateEndpoint() {
	// 使用传输加速 Endpoint 提升跨地域上传下载速度
	config := storage.Config{
		AccessKeyID:     "your-access-key-id",
		AccessKeySecret: "your-access-key-secret",
		Bucket:          "your-bucket-name",
		Region:          "cn-hangzhou",
		UseSSL:          true,
		Extra: map[string]interface{}{
			"use_accelerate": true, // 使用传输加速
		},
	}

	s, err := NewAliyunStorage(config)
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	// 跨地域上传会自动使用最优路径
	content := strings.NewReader("Large file content...")
	err = s.PutObject(ctx, "uploads/large-file.dat", content, 20, "application/octet-stream")
	if err != nil {
		panic(err)
	}

	// 传输加速适合跨国、跨地域的大文件传输
}

func Example_dualStackEndpoint() {
	// 使用双栈 Endpoint 支持 IPv4 和 IPv6
	config := storage.Config{
		AccessKeyID:     "your-access-key-id",
		AccessKeySecret: "your-access-key-secret",
		Bucket:          "your-bucket-name",
		Region:          "cn-hangzhou",
		UseSSL:          true,
		Extra: map[string]interface{}{
			"use_dual_stack": true, // 使用双栈 Endpoint
		},
	}

	s, err := NewAliyunStorage(config)
	if err != nil {
		panic(err)
	}

	_ = s // 客户端会自动选择 IPv4 或 IPv6
}
