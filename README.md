# storage-aliyun

阿里云 OSS 存储驱动，基于 [alibabacloud-oss-go-sdk-v2](https://github.com/aliyun/alibabacloud-oss-go-sdk-v2) 实现。

## 功能特性

- ✅ 完整支持阿里云 OSS SDK v2
- ✅ 实现统一的存储接口
- ✅ 支持对象上传、下载、删除
- ✅ 支持批量删除
- ✅ 支持对象复制
- ✅ 支持列出对象
- ✅ 支持生成签名 URL
- ✅ 支持自定义域名 (CNAME)
- ✅ 支持路径风格和虚拟主机风格
- ✅ 支持 SSL/TLS
- ✅ 支持超时配置
- ✅ 支持 CRC 校验控制

## 安装

```bash
go get github.com/lianglong/storage-aliyun
```

## 快速开始

```go
package main

import (
    "context"
    "fmt"
    "strings"
    "time"

    aliyunstorage "github.com/lianglong/storage-aliyun"
    "github.com/lianglong/storage"
)

func main() {
    // 创建配置
    config := storage.Config{
        AccessKeyID:     "your-access-key-id",
        AccessKeySecret: "your-access-key-secret",
        Bucket:          "your-bucket-name",
        Region:          "cn-hangzhou",
        UseSSL:          true,
        Timeout:         30 * time.Second,
    }

    // 创建存储实例
    s, err := aliyunstorage.NewAliyunStorage(config)
    if err != nil {
        panic(err)
    }

    ctx := context.Background()

    // 上传对象
    content := strings.NewReader("Hello, Aliyun OSS!")
    err = s.PutObject(ctx, "test/hello.txt", content, 18, "text/plain")
    if err != nil {
        panic(err)
    }

    // 获取对象
    reader, err := s.GetObject(ctx, "test/hello.txt")
    if err != nil {
        panic(err)
    }
    defer reader.Close()

    // 获取公共 URL
    url := s.GetPublicURL("test/hello.txt")
    fmt.Println("Public URL:", url)

    // 生成签名 URL (1小时有效)
    signedURL, err := s.GetSignedURL(ctx, "test/hello.txt", time.Hour)
    if err != nil {
        panic(err)
    }
    fmt.Println("Signed URL:", signedURL)
}
```

## 通过注册驱动使用

```go
package main

import (
    "context"
    "time"

    _ "github.com/lianglong/storage-aliyun" // 自动注册驱动
    "github.com/lianglong/storage"
)

func main() {
    config := storage.Config{
        Driver:          "aliyun",           // 设置驱动类型
        AccessKeyID:     "your-access-key-id",
        AccessKeySecret: "your-access-key-secret",
        Bucket:          "your-bucket-name",
        Region:          "cn-hangzhou",
        UseSSL:          true,
    }

    // 使用 storage.New 创建
    s, err := storage.New(config)
    if err != nil {
        panic(err)
    }

    ctx := context.Background()

    // 使用存储接口
    exists, err := s.ObjectExists(ctx, "test/file.txt")
    if err != nil {
        panic(err)
    }

    if !exists {
        println("Object does not exist")
    }
}
```

## 配置选项

### 基础配置

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| AccessKeyID | string | 是 | 阿里云访问密钥 ID |
| AccessKeySecret | string | 是 | 阿里云访问密钥 Secret |
| Bucket | string | 是 | 存储桶名称 |
| Region | string | 否 | 地域，如 cn-hangzhou |
| Endpoint | string | 否 | 自定义 endpoint，优先级高于 Region |
| UseSSL | bool | 否 | 是否使用 HTTPS，默认 false |
| PathStyle | bool | 否 | 是否使用路径风格，默认 false (使用虚拟主机风格) |
| Timeout | time.Duration | 否 | 请求超时时间 |

### 高级配置 (Extra)

通过 `Extra` 字段可以传递额外的配置：

```go
config := storage.Config{
    // ... 基础配置
    Extra: map[string]interface{}{
        "use_cname":      true,  // 使用自定义域名
        "disable_crc":    true,  // 禁用 CRC 校验
        "use_internal":   true,  // 使用内网 Endpoint
        "use_accelerate": true,  // 使用传输加速
        "use_dual_stack": true,  // 使用双栈 Endpoint (IPv4/IPv6)
    },
}
```

| 字段 | 类型 | 说明 |
|------|------|------|
| use_cname | bool | 是否使用 CNAME (自定义域名) |
| disable_crc | bool | 是否禁用 CRC64 校验 |
| use_internal | bool | 是否使用内网 Endpoint（适用于 ECS 访问 OSS，节省流量费用）|
| use_accelerate | bool | 是否使用传输加速 Endpoint（提升跨地域上传下载速度）|
| use_dual_stack | bool | 是否使用双栈 Endpoint（支持 IPv4 和 IPv6）|

#### 网络访问类型说明

阿里云 OSS 提供三种网络访问方式：

**1. 公网访问（默认）**
- 适用场景：任何网络环境
- 费用：收取公网流出流量费用
- Endpoint 格式：`oss-{region}.aliyuncs.com`

**2. 内网访问** ⭐
- 适用场景：同地域 ECS 访问 OSS
- 费用：**不收取流量费用**
- 配置：`Extra: map[string]interface{}{"use_internal": true}`
- Endpoint 格式：`oss-{region}-internal.aliyuncs.com`

**3. 传输加速**
- 适用场景：跨国、跨地域大文件传输
- 费用：收取传输加速费用
- 配置：`Extra: map[string]interface{}{"use_accelerate": true}`
- Endpoint 格式：`oss-accelerate.aliyuncs.com`


## 使用示例

### 上传对象

```go
ctx := context.Background()

// 简单上传
content := strings.NewReader("file content")
err := s.PutObject(ctx, "path/to/file.txt", content, 12, "text/plain")
if err != nil {
    panic(err)
}
```

### 下载对象

```go
// 获取对象内容
reader, err := s.GetObject(ctx, "path/to/file.txt")
if err != nil {
    panic(err)
}
defer reader.Close()

data, err := io.ReadAll(reader)
if err != nil {
    panic(err)
}
```

### 检查对象是否存在

```go
exists, err := s.ObjectExists(ctx, "path/to/file.txt")
if err != nil {
    panic(err)
}

if exists {
    fmt.Println("Object exists")
}
```

### 获取对象信息

```go
info, err := s.GetObjectInfo(ctx, "path/to/file.txt")
if err != nil {
    panic(err)
}

fmt.Printf("Size: %d bytes\n", info.Size)
fmt.Printf("ContentType: %s\n", info.ContentType)
fmt.Printf("LastModified: %s\n", info.LastModified)
fmt.Printf("ETag: %s\n", info.ETag)
```

### 列出对象

```go
// 列出前缀为 "documents/" 的对象，最多返回 100 个
result, err := s.ListObjects(ctx, "documents/", "", 100)
if err != nil {
    panic(err)
}

for _, obj := range result.Objects {
    fmt.Printf("Key: %s, Size: %d\n", obj.Key, obj.Size)
}

// 处理分页
if result.IsTruncated {
    nextResult, err := s.ListObjects(ctx, "documents/", result.NextMarker, 100)
    if err != nil {
        panic(err)
    }
    // 处理下一页结果
}
```

### 删除对象

```go
// 删除单个对象
err := s.DeleteObject(ctx, "path/to/file.txt")
if err != nil {
    panic(err)
}

// 批量删除
keys := []string{
    "temp/file1.txt",
    "temp/file2.txt",
    "temp/file3.txt",
}
err = s.DeleteObjects(ctx, keys)
if err != nil {
    panic(err)
}
```

### 复制对象

```go
// 在同一个 bucket 内复制对象
err := s.CopyObject(ctx, "source/file.txt", "destination/file.txt")
if err != nil {
    panic(err)
}
```

### 生成签名 URL

```go
// 生成 1 小时有效的签名 URL
signedURL, err := s.GetSignedURL(ctx, "private/document.pdf", 1*time.Hour)
if err != nil {
    panic(err)
}

fmt.Println("Signed URL:", signedURL)
// 可以将此 URL 分享给用户下载文件
```

### 获取公共 URL

```go
// 获取对象的公共访问 URL (适用于公共读的 bucket)
url := s.GetPublicURL("images/logo.png")
fmt.Println("Public URL:", url)
```

### 内网访问（ECS 场景）⭐

```go
// 在 ECS 上访问同地域的 OSS，使用内网 Endpoint 可节省流量费用
config := storage.Config{
    AccessKeyID:     "your-access-key-id",
    AccessKeySecret: "your-access-key-secret",
    Bucket:          "your-bucket",
    Region:          "cn-hangzhou",  // 必须与 ECS 同地域
    UseSSL:          true,
    Extra: map[string]interface{}{
        "use_internal": true,  // 启用内网访问
    },
}

s, err := NewAliyunStorage(config)
if err != nil {
    panic(err)
}

ctx := context.Background()

// 通过内网上传，不收取流量费用
content := strings.NewReader("Hello from ECS!")
err = s.PutObject(ctx, "data/file.txt", content, 16, "text/plain")
if err != nil {
    panic(err)
}

// 内网下载也不收取流量费用
reader, err := s.GetObject(ctx, "data/file.txt")
if err != nil {
    panic(err)
}
defer reader.Close()
```

**💡 内网访问使用建议**：
- ✅ ECS 和 OSS 必须在同一地域（如都在 cn-hangzhou）
- ✅ 可节省大量流量费用，特别适合大文件传输
- ✅ 内网带宽通常比公网更稳定
- ❌ 不能跨地域使用（如 ECS 在 cn-beijing，OSS 在 cn-hangzhou）

### 传输加速

```go
// 跨国或跨地域大文件传输，使用传输加速可显著提升速度
config := storage.Config{
    AccessKeyID:     "your-access-key-id",
    AccessKeySecret: "your-access-key-secret",
    Bucket:          "your-bucket",
    Region:          "cn-hangzhou",
    UseSSL:          true,
    Extra: map[string]interface{}{
        "use_accelerate": true,  // 启用传输加速
    },
}

s, err := NewAliyunStorage(config)
if err != nil {
    panic(err)
}

// 自动使用最优路径上传
// 适合海外用户访问国内 OSS，或国内用户访问海外 OSS
```

**💡 传输加速使用建议**：
- ✅ 适合跨国、跨地域的大文件传输
- ✅ 适合对速度要求较高的场景
- ⚠️ 需要开通传输加速功能
- ⚠️ 会产生额外的传输加速费用


## URL 风格

### 虚拟主机风格 (默认)

```go
config := storage.Config{
    // ...
    PathStyle: false, // 或不设置
}

// URL 格式: https://bucket-name.oss-cn-hangzhou.aliyuncs.com/path/to/file.txt
```

### 路径风格

```go
config := storage.Config{
    // ...
    PathStyle: true,
}

// URL 格式: https://oss-cn-hangzhou.aliyuncs.com/bucket-name/path/to/file.txt
```

### 自定义域名 (CNAME)

```go
config := storage.Config{
    // ...
    Endpoint: "cdn.example.com",
    Extra: map[string]interface{}{
        "use_cname": true,
    },
}

// URL 格式: https://cdn.example.com/path/to/file.txt
```

## 错误处理

```go
import "github.com/lianglong/storage"

_, err := s.GetObject(ctx, "nonexistent.txt")
if err != nil {
    if errors.Is(err, storage.ErrObjectNotFound) {
        fmt.Println("Object not found")
    } else {
        fmt.Printf("Error: %v\n", err)
    }
}
```

## 常见问题

### 1. 如何设置超时时间？

```go
config := storage.Config{
    // ...
    Timeout: 30 * time.Second, // 设置 30 秒超时
}
```

### 2. 如何使用内网 Endpoint？⭐

**方式一：推荐使用 Extra 配置（SDK v2 原生支持）**

```go
config := storage.Config{
    // ...
    Region: "cn-hangzhou",
    Extra: map[string]interface{}{
        "use_internal": true,  // SDK 会自动使用内网 Endpoint
    },
}
```

**方式二：手动指定 Endpoint**

```go
config := storage.Config{
    // ...
    Endpoint: "oss-cn-hangzhou-internal.aliyuncs.com",  // 手动指定内网 Endpoint
}
```

**💡 注意事项**：
- ECS 和 OSS 必须在同一地域
- 只能从阿里云内网访问（如 ECS、ECI 等）
- 从公网无法访问内网 Endpoint

### 3. 如何禁用 CRC 校验？

```go
config := storage.Config{
    // ...
    Extra: map[string]interface{}{
        "disable_crc": true,
    },
}
```

### 4. 支持哪些地域？

常用地域代码：
- `cn-hangzhou` - 华东1（杭州）
- `cn-shanghai` - 华东2（上海）
- `cn-beijing` - 华北2（北京）
- `cn-shenzhen` - 华南1（深圳）
- `cn-guangzhou` - 华南2（广州）
- `cn-zhangjiakou` - 华北3（张家口）
- `cn-chengdu` - 西南1（成都）
- 更多地域请参考[阿里云文档](https://help.aliyun.com/document_detail/31837.html)

### 5. 内网访问和公网访问有什么区别？

| 对比项 | 公网访问 | 内网访问 |
|-------|---------|---------|
| 访问方式 | 互联网 | 阿里云内网 |
| 流量费用 | **收费** | **免费** ⭐ |
| 网络速度 | 受公网影响 | 稳定、速度快 |
| 适用场景 | 任何环境 | 同地域 ECS/ECI 等 |
| Endpoint | oss-{region}.aliyuncs.com | oss-{region}-internal.aliyuncs.com |

### 6. 如何选择合适的 Endpoint 类型？

**决策树**：

```
是否在阿里云 ECS 上运行？
├─ 是 → ECS 和 OSS 是否在同一地域？
│         ├─ 是 → 使用内网 Endpoint (use_internal: true) ✅ 节省流量费用
│         └─ 否 → 是否需要跨地域加速？
│                  ├─ 是 → 使用传输加速 (use_accelerate: true)
│                  └─ 否 → 使用公网 Endpoint（默认）
└─ 否 → 是否有跨国访问需求？
         ├─ 是 → 使用传输加速 (use_accelerate: true)
         └─ 否 → 使用公网 Endpoint（默认）
```


## 性能优化建议

1. **复用存储实例**：避免频繁创建和销毁客户端
2. **合理设置超时**：根据网络环境设置合适的超时时间
3. **批量操作**：使用 `DeleteObjects` 进行批量删除
4. **使用内网 Endpoint**：在 ECS 上访问 OSS 时使用内网 Endpoint

## 依赖

- [github.com/aliyun/alibabacloud-oss-go-sdk-v2](https://github.com/aliyun/alibabacloud-oss-go-sdk-v2) v1.3.0+
- [github.com/lianglong/storage](https://github.com/lianglong/storage) v1.0.0+

## 测试

运行单元测试：

```bash
go test -v ./...
```

运行基准测试：

```bash
go test -bench=. -benchmem
```

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

## 更新日志

### v1.0.0 (2025-01-01)
- ✨ 升级到阿里云 OSS SDK v2
- ✨ 实现完整的存储接口
- ✨ 支持所有基础对象操作
- ✨ 支持签名 URL 生成
- ✨ 完善的错误处理
- 📝 完整的文档和示例

## 相关链接

- [阿里云 OSS 文档](https://help.aliyun.com/product/31815.html)
- [OSS Go SDK v2 文档](https://help.aliyun.com/zh/oss/developer-reference/manual-for-go-sdk-v2/)
- [Storage 统一接口](https://github.com/lianglong/storage)
