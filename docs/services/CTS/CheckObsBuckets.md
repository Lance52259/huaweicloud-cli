# CheckObsBuckets

检查已经配置OBS桶是否可以成功转储。

- 云服务：CTS（CTS）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/checkbucket`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账户id，参见《云审计服务API参考》“获取账号ID和项目ID”章节。
  --buckets.[N].bucket_location
    optional    string    body    标识OBS桶位置。
  --buckets.[N].bucket_name
    optional    string    body    标识OBS桶名称。由数字或字母开头，支持小写字母、数字、“-”、“.”，长度为3～63个字符。
  --buckets.[N].is_support_trace_files_encryption
    optional    boolean    body    事件文件转储加密功能开关。
    该参数必须与kms_id参数同时使用。
  --buckets.[N].kms_id
    optional    string    body    事件文件转储加密所采用的秘钥id，is_support_trace_files_encryption"参数值为“是”时，此参数为必选项。
```

## 请求示例

1. 执行 `hcloud CTS CheckObsBuckets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CTS CheckObsBuckets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "buckets": [
      {
        "bucket_location": "value",
        "bucket_name": "value",
        "is_support_trace_files_encryption": true,
        "kms_id": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CTS CheckObsBuckets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  buckets.[N].bucket_name
    string    标识OBS桶名称。由数字或字母开头，支持小写字母、数字、“-”、“.”，长度为3～63个字符。
  buckets.[N].bucket_location
    string    标识桶位置。
  buckets.[N].kms_id
    string    事件文件转储加密所采用的秘钥id。 如果is_support_trace_files_encryption"参数值为“是”时，此参数为必选项。
  buckets.[N].is_support_trace_files_encryption
    boolean    事件文件转储加密功能开关。
    该参数必须与kms_id参数同时使用。
  buckets.[N].check_bucket_response.error_code
    string    错误码。
  buckets.[N].check_bucket_response.error_message
    string    错误信息。
  buckets.[N].check_bucket_response.response_code
    integer    返回的http状态码。
  buckets.[N].check_bucket_response.success
    boolean    是否成功转储。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "buckets": [
    {
      "bucket_location": "cn-north-1",
      "bucket_name": "bucket1",
      "check_bucket_response": {
        "response_code": 200,
        "success": true
      },
      "is_support_trace_files_encryption": false,
      "kms_id": "1f26f8d8-65d4-436b-bea2-bd0ac1984f71"
    },
    {
      "bucket_location": "cn-north-2",
      "bucket_name": "bucket2",
      "check_bucket_response": {
        "error_code": "OBS.NoSuchBucket",
        "error_message": "Error message:Request Error.OBS servcie Error Message.",
        "response_code": 404,
        "success": false
      },
      "is_support_trace_files_encryption": false,
      "kms_id": "0c1b7d87-5186-411a-86ce-ed3b2ec848c9"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
