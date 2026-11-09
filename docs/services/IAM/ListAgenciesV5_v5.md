# ListAgenciesV5

该接口可以用于查询指定条件下的委托及信任委托列表。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/agencies`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    每页显示的条目数量，范围为1到200条，默认为100条。
  --marker
    optional    string    query    分页标记，长度为4到400个字符，只包含字母、数字、"+"、"/"、"="、"-"和"_"的字符串。
  --path_prefix
    optional    string    query    资源路径前缀，由若干段字符串拼接而成，每段先包含一个或多个字母、数字、"."、","、"+"、"@"、"="、"_"或"-"，并以"/"结尾，例如"foo/bar/"。
```

## 请求示例

```bash
hcloud IAM ListAgenciesV5/v5 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agencies.[N].urn
    string    统一资源名称。
  agencies.[N].trust_policy
    string    信任委托信任策略的策略文档的json格式。下面的字符`= < > ( ) |`是语法中的特殊字符，不包含在信任策略中。
    
    问号`?`表示元素是可选的。例如`sid_block?`。
    
    竖线`|`表示可选项，括号定义了可选项的范围。例如`("Allow" | "Deny")`。
    
    当一个元素允许多个值时，使用重复值`,`以及`...`表示。例如`[ <policy_statement>, <policy_statement>, ... ]`。
    
    下面的递归文法描述了信任策略的语法：
    ```
    policy = {
      <version_block>,
      <statement_block>
    }
    
    <version_block> = "Version" : ("5.0")
    
    <statement_block> = "Statement" : [ <policy_statement>, <policy_statement>, ... ]
    
    <policy_statement> = {
      <sid_block?>,
      <principal_block>,
      <effect_block>,
      <action_block>,
      <resource_block?>,
      <condition_block?>
    }
    
    <sid_block> = "Sid" : <sid_string>
    
    <principal_block> = ("Principal" | "NotPrincipal") : <principal_map>
    
    <principal_map> = { <principal_map_entry>, <principal_map_entry>, ... }
    
    <principal_map_entry> = ("IAM" | "Service" | "Identity_provider") : [ <principal_id_string>, ... | <service_principal_string>, ... | <identity_provider_principal_string>, ... ]
    
    <effect_block> = "Effect" : ("Allow" | "Deny")
    
    <action_block> = ("Action" | "NotAction") : [ <action_string>, <action_string>, ... ]
    
    <resource_block> = ("Resource" | "NotResource") : [ <resource_string>, <resource_string>, ... ]
    
    <condition_block> = "Condition" : { <condition_map> }
    
    <condition_map> = {
      <condition_type_string> : { <condition_key_string> : <condition_value_list> },
      <condition_type_string> : { <condition_key_string> : <condition_value_list> },
      ...
    }
    
    <condition_value_list> = ( <condition_value> | [ <condition_value>, <condition_value>, ... ] )
    
    <condition_value> = "string"
    ```
  agencies.[N].created_at
    string    委托或信任委托创建时间。
  agencies.[N].description
    string    委托或信任委托描述信息。
  agencies.[N].max_session_duration
    integer    委托或信任委托最大会话时长，默认为3600秒，取值范围为[3600,43200]。
  agencies.[N].path
    string    资源路径，默认为空串。由若干段字符串拼接而成，每段先包含一个或多个字母、数字、"."、","、"+"、"@"、"="、"_"或"-"，并以"/"结尾，例如"foo/bar/"。
  agencies.[N].agency_id
    string    委托或信任委托ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  agencies.[N].agency_name
    string    委托或信任委托名称，长度为1到64个字符，只包含字母、数字、"_"、"+"、"="、","、"."、"@"和"-"的字符串。
  agencies.[N].trust_domain_id
    string    被委托方账号ID，仅存在于委托中，不存在于信任委托中。
  agencies.[N].trust_domain_name
    string    被委托方账号名，仅存在于委托中，不存在于信任委托中。
  page_info.next_marker
    string    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agencies": [
    {
      "agency_id": "string",
      "agency_name": "name",
      "created_at": "2023-09-21T01:17:19.59Z",
      "description": "description",
      "max_session_duration": 3600,
      "path": "",
      "trust_domain_id": null,
      "trust_domain_name": null,
      "trust_policy": "{\"Version\":\"5.0\",\"Statement\":[{\"Action\":[\"sts:agencies:assume\",\"sts::tagSession\",\"sts::setSourceIdentity\"],\"Effect\":\"Allow\",\"Principal\":{\"IAM\":[\"xxx\"]}}]}",
      "urn": "iam::accountid:agency:name"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "marker"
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
