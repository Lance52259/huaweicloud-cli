# UpdateGroupV5

该接口可以用于修改用户组信息。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/groups/{{group_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    用户组ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  --new_group_description
    optional    string    body    用户组描述信息，长度为0到255字符，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\\"、"$"、"^"和"*"的字符串。
  --new_group_name
    optional    string    body    用户组名，长度为1到128个字符，可包含中文、英文、数字、空格、"_"、"-"、"{"和"}"的字符串。
```

## 请求示例

```bash
hcloud IAM UpdateGroupV5/v5 --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group.group_id
    string    用户组ID。
  group.group_name
    string    用户组名，长度为1到128个字符，可包含中文、英文、数字、空格、"_"、"-"、"{"和"}"的字符串。
  group.created_at
    string    用户组创建时间。
  group.urn
    string    统一资源名称。
  group.description
    string    用户组描述信息，长度为0到255字符，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\\"、"$"、"^"和"*"的字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group": {
    "created_at": "2023-09-11T10:13:25.414Z",
    "description": "description",
    "group_id": "string",
    "group_name": "name",
    "urn": "iam::accountid:group:name"
  }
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
