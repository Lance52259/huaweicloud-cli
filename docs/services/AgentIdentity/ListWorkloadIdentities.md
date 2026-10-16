# ListWorkloadIdentities

Lists workload identities.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/workload-identities`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页显示的条目数量。
  --marker
    optional    string    query    分页标记。
```

## 请求示例

```bash
hcloud AgentIdentity ListWorkloadIdentities --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    -
  page_info.current_count
    integer    本页返回条目数量。
  page_info.next_marker
    string    如果存在，则表示还有后续的条目未显示在当前返回体中。请使用该值作为下一次请求的分页标记参数以获得下一页信息。请反复调用该接口直至该字段不存在。
  workload_identities
    array    -
  workload_identities.authorizer_type
    string    -
  workload_identities.created_at
    string    -
  workload_identities.created_by
    string    -
  workload_identities.created_by.identifier
    string    工作负载身份创建者标识
  workload_identities.created_by.type
    string    工作负载身份创建者类型
  workload_identities.name
    string    -
  workload_identities.tags
    array    自定义标签列表。
  workload_identities.tags.key
    string    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  workload_identities.tags.value
    string    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
  workload_identities.updated_at
    string    -
  workload_identities.urn
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "workload_identities": [
    {
      "authorizer_type": "CUSTOM_JWT",
      "created_at": "2025-01-01T00:00:00Z",
      "created_by": {
        "identifier": "string",
        "type": "CUSTOMER"
      },
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "2025-01-01T00:00:00Z",
      "urn": "string"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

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
