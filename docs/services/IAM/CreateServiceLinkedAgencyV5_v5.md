# CreateServiceLinkedAgencyV5

该接口可以用于创建服务关联委托。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/service-linked-agencies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --service_principal
    required    string    body    服务主体，由"service."开头，后跟一个长度为1到56个字符，只包含字母、数字和"-"的字符串。
  --description
    optional    string    body    服务关联委托描述信息，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\\"、"$"、"^"和"*"的字符串。
```

## 请求示例

```bash
hcloud IAM CreateServiceLinkedAgencyV5/v5 --cli-profile=profileName --service_principal=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "agency": {
    "agency_id": "id",
    "agency_name": "name",
    "created_at": "2023-09-11T10:13:25.414Z",
    "description": "description",
    "max_session_duration": 3600,
    "path": "service-linked-agency/service.xxx/",
    "trust_domain_id": null,
    "trust_domain_name": null,
    "trust_policy": "{\"Version\":\"5.0\",\"Statement\":[{\"Action\":[\"sts:agencies:assume\",\"sts::tagSession\",\"sts::setSourceIdentity\"],\"Effect\":\"Allow\",\"Principal\":{\"Service\":[\"service.xxx\"]}}]}",
    "urn": "iam::accountid:agency:service-linked-agency/service.xxx/name"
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
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
