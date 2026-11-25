# GetPolicyV5

该接口可以用于通过身份策略ID获取身份策略信息。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/policies/{{policy_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，可以为中文（"zh-cn"）或英文（"en-us"），默认为中文。
  --policy_id
    required    string    path    身份策略ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
```

## 请求示例

```bash
hcloud IAM GetPolicyV5/v5 --cli-profile=profileName --policy_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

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
  policy.tags.[N].tag_key
    string    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,64]。
  policy.tags.[N].tag_value
    string    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,128]。
```

## 输出示例

### 成功响应示例（HTTP 200）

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
    "tags": [
      {
        "tag_key": "key",
        "tag_value": "value"
      }
    ],
    "updated_at": "2023-09-25T07:49:11.582Z",
    "urn": "iam::accountid:policy:name"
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
