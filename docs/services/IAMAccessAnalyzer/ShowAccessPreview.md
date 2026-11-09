# ShowAccessPreview

获取相关访问预览的信息。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/analyzers/{{analyzer_id}}/access-previews/{{access_preview_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --access_preview_id
    required    string    path    访问预览的唯一标识符。
  --analyzer_id
    required    string    path    分析器的唯一标识符。
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer ShowAccessPreview --cli-profile=profileName --access_preview_id=value --analyzer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  access_preview.access_preview_id
    string    访问预览的唯一标识符。
  access_preview.analyzer_id
    string    分析器的唯一标识符。
  access_preview.configurations.iam_agency.trust_policy
    string    该策略JSON格式策略文档。
  access_preview.configurations.obs_bucket.bucket_acl
    string    桶ACL xml文件的string格式。
  access_preview.configurations.obs_bucket.bucket_policy
    string    该策略JSON格式策略文档。
  access_preview.configurations.kms_cmk.grants
    string    用于加密密钥的授权。
  access_preview.created_at
    string    访问预览创建时间。
  access_preview.status
    string    访问预览的状态。
    - creating：创建中
    - completed：创建成功
    - failed：创建失败
  access_preview.status_reason.code
    string    访问预览当前状态的原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_preview": {
    "access_preview_id": "{access_preview_id}",
    "analyzer_id": "{analyzer_id}",
    "configurations": {
      "iam_agency": {
        "trust_policy": "{\"Version\":\"5.0\",\"Statement\":[{\"Condition\":{\"StringMatch\":{\"g:PrincipalOrgId\":[\"org_id\"]}},\"Action\":[\"sts:agencies:assume\",\"sts::tagSession\",\"sts::setSourceIdentity\"],\"Effect\":\"Allow\",\"Principal\":{\"IAM\":[\"dd...\"]}}]}"
      }
    },
    "created_at": "2023-09-07T07:26:23.440Z",
    "status": "completed"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
