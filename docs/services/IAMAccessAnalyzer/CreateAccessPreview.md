# CreateAccessPreview

创建访问预览。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/analyzers/{{analyzer_id}}/access-previews`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --resource_urn
    required    string    body    资源的唯一资源标识符。
  --configurations.iam_agency.trust_policy
    optional    string    body    该策略JSON格式策略文档。
  --configurations.kms_cmk.grants
    optional    string    body    用于加密密钥的授权。
  --configurations.obs_bucket.bucket_acl
    optional    string    body    桶ACL xml文件的string格式。
  --configurations.obs_bucket.bucket_policy
    optional    string    body    该策略JSON格式策略文档。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAMAccessAnalyzer CreateAccessPreview --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer CreateAccessPreview --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configurations": {
      "iam_agency": {
        "trust_policy": "string"
      },
      "kms_cmk": {
        "grants": "string"
      },
      "obs_bucket": {
        "bucket_acl": "string",
        "bucket_policy": "string"
      }
    },
    "resource_urn": "string"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAMAccessAnalyzer CreateAccessPreview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  access_preview_id
    string    访问预览的唯一标识符。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "access_preview_id": "{access_preview_id}"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
