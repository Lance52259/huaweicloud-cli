# ListModels

获取指定供应商下的模型列表，支持分页。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/model-providers/{{provider_id}}/models`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListModels --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListModels --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListModels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
