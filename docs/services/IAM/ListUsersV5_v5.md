# ListUsersV5

该接口可以用于查询IAM用户列表。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/users`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --access_key_id
    optional    string    query    永久访问密钥ID，即AK。
  --group_id
    optional    string    query    用户组ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  --limit
    optional    integer    query    每页显示的条目数量，范围为1到200条，默认为100条。
  --marker
    optional    string    query    分页标记，长度为4到400个字符，只包含字母、数字、"+"、"/"、"="、"-"和"_"的字符串。
  --service_specific_credential_id
    optional    string    query    **参数解释**：
    服务专属凭证的标识符 ID。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度固定为20，格式为HSSC + 16位随机字符，只能包含大小写字母和数字。
    
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM ListUsersV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM ListUsersV5/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "access_key_id": "value",
    "group_id": "value",
    "limit": 1,
    "marker": "value",
    "service_specific_credential_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM ListUsersV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].description
    string    IAM用户描述信息，长度为0到255个字符，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\\"、"$"、"^"和"*"的字符串。
  users.[N].user_name
    string    IAM用户名，长度为1到64个字符，只包含字母、数字、"_"、"-"、"."和空格的字符串，且首位不能为数字。
  users.[N].is_root_user
    boolean    IAM用户是否为根用户。
  users.[N].created_at
    string    IAM用户创建时间。
  users.[N].user_id
    string    IAM用户ID。
  users.[N].urn
    string    统一资源名称。
  users.[N].enabled
    boolean    IAM用户是否启用。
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
    "next_marker": "marker"
  },
  "users": [
    {
      "created_at": "2023-04-26T03:49:42Z",
      "description": "description",
      "enabled": true,
      "is_root_user": false,
      "urn": "iam::accountid:user:name",
      "user_id": "string",
      "user_name": "name"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
