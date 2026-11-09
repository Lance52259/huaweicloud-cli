# ListAttachedAgencyPoliciesV5

该接口可用于查询指定委托或信任委托附加的所有身份策略。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/agencies/{{agency_id}}/attached-policies`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_id
    required    string    path    委托或信任委托ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  --limit
    optional    integer    query    每页显示的条目数量，范围为1到200条，默认为100条。
  --marker
    optional    string    query    分页标记，长度为4到400个字符，只包含字母、数字、"+"、"/"、"="、"-"和"_"的字符串。
```

## 请求示例

```bash
hcloud IAM ListAttachedAgencyPoliciesV5/v5 --cli-profile=profileName --agency_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attached_policies.[N].policy_name
    string    身份策略名称，长度为1到128个字符，只包含字母、数字、"_"、"+"、"="、"."、"@"和"-"的字符串。
  attached_policies.[N].policy_id
    string    身份策略ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  attached_policies.[N].urn
    string    统一资源名称。
  attached_policies.[N].attached_at
    string    身份策略的附加时间。
  page_info.next_marker
    string    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attached_policies": [
    {
      "attached_at": "2023-09-25T09:31:44.935Z",
      "policy_id": "string",
      "policy_name": "name",
      "urn": "iam::accountid:policy:name"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "marker"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
