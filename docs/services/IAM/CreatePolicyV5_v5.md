# CreatePolicyV5

该接口可以用于创建一个默认版本为v1的新自定义身份策略。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`POST /v5/policies`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_document
    required    string    body    自定义身份策略或系统预置身份策略的策略文档的json格式。下面的字符`= < > ( ) |`是语法中的特殊字符，不包含在身份策略中。
    
    问号`?`表示元素是可选的。例如`sid_block?`。
    
    竖线`|`表示可选项，括号定义了可选项的范围。例如`("Allow" | "Deny")`。
    
    当一个元素允许多个值时，使用重复值`,`以及`...`表示。例如`[ <policy_statement>, <policy_statement>, ... ]`。
    
    下面的递归文法描述了身份策略的语法：
    ```
    policy = {
      <version_block>,
      <statement_block>
    }
    
    <version_block> = "Version" : ("5.0")
    
    <statement_block> = "Statement" : [ <policy_statement>, <policy_statement>, ... ]
    
    <policy_statement> = {
      <sid_block?>,
      <effect_block>,
      <action_block>,
      <resource_block?>,
      <condition_block?>
    }
    
    <sid_block> = "Sid" : <sid_string>
    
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
  --policy_name
    required    string    body    身份策略名称，长度为1到128个字符，只包含字母、数字、"_"、"+"、"="、"."、"@"和"-"的字符串。
  --description
    optional    string    body    **参数解释**：
    身份策略描述信息。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度范围为[0,1000]。
    
    **默认取值**：
    不涉及。
  --path
    optional    string    body    资源路径，默认为空串。由若干段字符串拼接而成，每段先包含一个或多个字母、数字、"."、","、"+"、"@"、"="、"_"或"-"，并以"/"结尾，例如"foo/bar/"。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM CreatePolicyV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM CreatePolicyV5/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "path": "string",
    "policy_document": "string",
    "policy_name": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM CreatePolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  policy.policy_type
    string    身份策略类型，可以为“自定义”（custom）或“系统预置”（system）。
  policy.policy_name
    string    身份策略名称，长度为1到128个字符，只包含字母、数字、"_"、"+"、"="、"."、"@"和"-"的字符串。
  policy.policy_id
    string    身份策略ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  policy.urn
    string    统一资源名称。
  policy.path
    string    资源路径，默认为空串。由若干段字符串拼接而成，每段先包含一个或多个字母、数字、"."、","、"+"、"@"、"="、"_"或"-"，并以"/"结尾，例如"foo/bar/"。
  policy.default_version_id
    string    默认版本号。
  policy.attachment_count
    integer    附加了本身份策略的实体数量。
  policy.description
    string    **参数解释**：
    身份策略描述信息。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度范围为[0,1000]。
    
    **默认取值**：
    不涉及。
  policy.created_at
    string    身份策略创建时间。
  policy.updated_at
    string    身份策略默认版本最近一次的更新时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "policy": {
    "attachment_count": 0,
    "created_at": "2023-09-25T07:49:11.582Z",
    "default_version_id": "v1",
    "description": "description",
    "path": "",
    "policy_id": "string",
    "policy_name": "name",
    "policy_type": "custom",
    "updated_at": "2023-09-25T07:49:11.582Z",
    "urn": "iam::accountid:policy:name"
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
