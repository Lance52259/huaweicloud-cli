# ListServiceSpecificCredentialsV5

该接口可以用于查询服务专属凭证列表。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/service-specific-credentials`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，可以为中文（"zh-cn"）或英文（"en-us"），默认为中文。
  --limit
    optional    integer    query    每页显示的条目数量，范围为1到200条，默认为100条。
  --marker
    optional    string    query    分页标记，长度为4到400个字符，只包含字母、数字、"+"、"/"、"="、"-"和"_"的字符串。
  --service_name
    optional    string    query    将结果过滤为仅包含指定服务的凭证。
  --user_id
    optional    string    query    IAM用户ID。
```

## 请求示例

1. 执行 `hcloud IAM ListServiceSpecificCredentialsV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM ListServiceSpecificCredentialsV5/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "service_name": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud IAM ListServiceSpecificCredentialsV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "string"
  },
  "service_specific_credentials": [
    {
      "created_at": "2026-07-28T11:34:57.812Z",
      "credential_id": "string",
      "credential_mask": "string******string",
      "description": "string",
      "expires_at": "2026-07-28T11:34:57.812Z",
      "service_name": "string",
      "status": "string",
      "user_id": "stringstringstringstringstringstringstringstringstringstringstri",
      "user_name": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
