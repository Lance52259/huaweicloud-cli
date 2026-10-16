# ListModelGroupProviders

分页查询模型组关联的供应商。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/model-groups/{{group_id}}/providers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    模型组id。
  --limit
    optional    integer    query    分页大小，默认20。
  --offset
    optional    integer    query    偏移量，默认0。
```

## 请求示例

```bash
hcloud Workspace ListModelGroupProviders --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N].id
    string    关联记录id。
  items.[N].group_id
    string    分组id。
  items.[N].provider_id
    string    供应商id。
  items.[N].provider_name
    string    供应商名称。
  items.[N].provider_type
    string    供应商类型。
  items.[N].base_url
    string    供应商base_url。
  items.[N].connection_status
    string    连接状态。
  items.[N].create_time
    string    创建时间（ISO8601格式，UTC时区）。
  items.[N].update_time
    string    更新时间（ISO8601格式，UTC时区）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "base_url": "https://api.openai.com/v3/ai-agents",
      "connection_status": "connected",
      "create_time": "2026-05-12T10:00:00Z",
      "group_id": "group-uuid-001",
      "id": "gp-uuid-001",
      "provider_id": "provider-uuid-001",
      "provider_name": "OpenAI",
      "provider_type": "openai",
      "update_time": "2026-05-12T10:00:00Z"
    },
    {
      "base_url": "https://api-ap-southeast-1.modelarts-maas.com/v2",
      "connection_status": "connected",
      "create_time": "2026-05-12T10:00:00Z",
      "group_id": "group-uuid-001",
      "id": "gp-uuid-002",
      "provider_id": "provider-uuid-002",
      "provider_name": "华为云MAAS",
      "provider_type": "hw_maas",
      "update_time": "2026-05-12T10:00:00Z"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
