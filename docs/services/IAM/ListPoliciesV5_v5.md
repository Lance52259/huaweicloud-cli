# ListPoliciesV5

该接口可以用于查询所有身份策略，包含系统预置身份策略和自定义身份策略。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/policies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IAM ListPoliciesV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM ListPoliciesV5/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud IAM ListPoliciesV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
