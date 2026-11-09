# ListPoliciesV5

该接口可以用于查询所有身份策略，包含系统预置身份策略和自定义身份策略。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/policies`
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
  --only_attached
    optional    boolean    query    是否仅列举存在附加实体的身份策略。
  --path_prefix
    optional    string    query    资源路径前缀，由若干段字符串拼接而成，每段先包含一个或多个字母、数字、"."、","、"+"、"@"、"="、"_"或"-"，并以"/"结尾，例如"foo/bar/"。
  --policy_type
    optional    string    query    身份策略类型，可以为“自定义”（custom）或“系统预置”（system）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM ListPoliciesV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM ListPoliciesV5/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "only_attached": true,
    "path_prefix": "value",
    "policy_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM ListPoliciesV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].policy_type
    string    身份策略类型，可以为“自定义”（custom）或“系统预置”（system）。
  policies.[N].policy_name
    string    身份策略名称，长度为1到128个字符，只包含字母、数字、"_"、"+"、"="、"."、"@"和"-"的字符串。
  policies.[N].policy_id
    string    身份策略ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  policies.[N].urn
    string    统一资源名称。
  policies.[N].path
    string    资源路径，默认为空串。由若干段字符串拼接而成，每段先包含一个或多个字母、数字、"."、","、"+"、"@"、"="、"_"或"-"，并以"/"结尾，例如"foo/bar/"。
  policies.[N].default_version_id
    string    默认版本号。
  policies.[N].attachment_count
    integer    附加了本身份策略的实体数量。
  policies.[N].description
    string    **参数解释**：
    身份策略描述信息。
    
    **约束限制**：
    不涉及。
    
    **取值范围**：
    长度范围为[0,1000]。
    
    **默认取值**：
    不涉及。
  policies.[N].created_at
    string    身份策略创建时间。
  policies.[N].updated_at
    string    身份策略默认版本最近一次的更新时间。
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
  "policies": [
    {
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
  ]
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
