# UpdateModelGroup

更新模型组信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v3/ai-agents/model-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    模型组id。
  --default_model_id
    optional    string    body    默认模型ID。
  --description
    optional    string    body    分组描述。
  --name
    optional    string    body    分组名称。
  --priority
    optional    integer    body    分组优先级，最小值为1。
```

## 请求示例

1. 执行 `hcloud Workspace UpdateModelGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateModelGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "default_model_id": "value",
    "description": "value",
    "name": "value",
    "priority": 1
  },
  "path": {
    "group_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateModelGroup --cli-profile=profileName --cli-jsonInput=request.json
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
  "default_model_id": "model-uuid-002",
  "description": "更新后的描述",
  "id": "group-uuid-001",
  "name": "文本摘要模型组（已更新）",
  "priority": 1,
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
  "update_time": "2026-05-12T12:00:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
