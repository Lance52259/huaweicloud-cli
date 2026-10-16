# ListEntitiesForPolicyV5

该接口可用于查询指定身份策略附加的所有实体。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/policies/{{policy_id}}/attached-entities`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --policy_id
    required    string    path    身份策略ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
  --entity_type
    optional    string    query    实体类型，包含user、 group 和 agency三种类型。
  --limit
    optional    integer    query    每页显示的条目数量，范围为1到200条，默认为100条。
  --marker
    optional    string    query    分页标记，长度为4到400个字符，只包含字母、数字、"+"、"/"、"="、"-"和"_"的字符串。
```

## 请求示例

1. 执行 `hcloud IAM ListEntitiesForPolicyV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM ListEntitiesForPolicyV5/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "policy_id": "value"
  },
  "query": {
    "entity_type": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud IAM ListEntitiesForPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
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
    "current_count": 3,
    "next_marker": "marker"
  },
  "policy_agencies": [
    {
      "agency_id": "string",
      "attached_at": "2023-09-25T09:29:06.817Z"
    }
  ],
  "policy_groups": [
    {
      "attached_at": "2023-09-25T09:29:06.817Z",
      "group_id": "string"
    }
  ],
  "policy_users": [
    {
      "attached_at": "2023-09-25T09:29:06.817Z",
      "user_id": "string"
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
