# ListModels

获取指定供应商下的模型列表，支持分页。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/model-providers/{{provider_id}}/models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --provider_id
    required    string    path    供应商id。
  --group_id
    optional    string    query    分组ID筛选。
  --limit
    optional    integer    query    每页数量，默认10。
  --name
    optional    string    query    名称模糊搜索。
  --offset
    optional    integer    query    偏移量，默认0。
```

## 请求示例

1. 执行 `hcloud Workspace ListModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListModels --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "provider_id": "value"
  },
  "query": {
    "group_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud Workspace ListModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N]
    array<string>    模型列表项信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "description": "多模态理解大模型",
      "id": "model-uuid-001",
      "input": [
        "text",
        "image"
      ],
      "is_builtin": true,
      "name": "Qwen3-VL-Plus",
      "provider_model_id": "qwen3-vl-plus:free"
    },
    {
      "description": "通用对话大模型",
      "id": "model-uuid-002",
      "input": [
        "text"
      ],
      "is_builtin": true,
      "name": "Qwen3-72B-Chat",
      "provider_model_id": "qwen3-72b-chat"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
