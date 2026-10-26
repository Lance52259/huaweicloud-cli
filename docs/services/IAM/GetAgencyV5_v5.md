# GetAgencyV5

该接口可以用于查询委托或信任委托详情。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/agencies/{{agency_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_id
    required    string    path    委托或信任委托ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
```

## 请求示例

```bash
hcloud IAM GetAgencyV5/v5 --cli-profile=profileName --agency_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency": {
    "agency_id": "string",
    "agency_name": "name",
    "created_at": "2023-09-21T01:17:19.59Z",
    "description": "description",
    "max_session_duration": 3600,
    "path": "",
    "tags": [
      {
        "tag_key": "key",
        "tag_value": "value"
      }
    ],
    "trust_domain_id": null,
    "trust_domain_name": null,
    "trust_policy": "{\"Version\":\"5.0\",\"Statement\":[{\"Action\":[\"sts:agencies:assume\",\"sts::tagSession\",\"sts::setSourceIdentity\"],\"Effect\":\"Allow\",\"Principal\":{\"IAM\":[\"xxx\"]}}]}",
    "urn": "iam::accountid:agency:name"
  }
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
