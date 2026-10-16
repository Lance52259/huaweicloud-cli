# ListAgenciesV5

该接口可以用于查询指定条件下的委托及信任委托列表。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/agencies`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
