# ShowModelGroup

查询模型组详情，包含关联的供应商简化信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/model-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    模型组id。
```

## 请求示例

```bash
hcloud Workspace ShowModelGroup --cli-profile=profileName --group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    分组id。
  name
    string    分组名称。
  description
    string    分组描述。
  priority
    integer    分组优先级。
  default_model_id
    string    默认模型ID。
  providers.[N].id
    string    供应商id。
  providers.[N].provider_name
    string    供应商名称。
  create_time
    string    创建时间（ISO8601格式，UTC时区）。
  update_time
    string    更新时间（ISO8601格式，UTC时区）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2026-05-12T10:00:00Z",
  "default_model_id": "model-uuid-001",
  "description": "用于文本摘要任务的所有可用供应商和模型",
  "id": "group-uuid-001",
  "name": "文本摘要模型组",
  "priority": 0,
  "providers": [
    {
      "id": "provider-uuid-001",
      "provider_name": "OpenAI"
    },
    {
      "id": "provider-uuid-002",
      "provider_name": "华为云MAAS"
    }
  ],
  "update_time": "2026-05-12T10:00:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
