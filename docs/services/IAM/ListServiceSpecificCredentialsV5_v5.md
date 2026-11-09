# ListServiceSpecificCredentialsV5

该接口可以用于查询服务专属凭证列表。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/service-specific-credentials`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IAM ListServiceSpecificCredentialsV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM ListServiceSpecificCredentialsV5/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM ListServiceSpecificCredentialsV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_specific_credentials.[N].created_at
    string    创建日期和时间，ISO 8601格式。
  service_specific_credentials.[N].service_name
    string    关联的服务名称。
  service_specific_credentials.[N].credential_id
    string    凭证标识符ID。
  service_specific_credentials.[N].status
    string    凭证状态。
  service_specific_credentials.[N].user_id
    string    与服务专属凭证关联的IAM用户ID。
  service_specific_credentials.[N].user_name
    string    关联的IAM用户名称。
  service_specific_credentials.[N].expires_at
    string    过期日期和时间，仅指定credential_age_days时返回。
  service_specific_credentials.[N].credential_mask
    string    凭证的掩码值。
  service_specific_credentials.[N].description
    string    凭证描述。
  page_info.next_marker
    string    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
  page_info.current_count
    integer    本页返回条目数量。
```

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
