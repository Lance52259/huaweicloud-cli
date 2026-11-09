# UpdateModelGroup

更新模型组信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v3/ai-agents/model-groups/{{group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateModelGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateModelGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "default_model_id": "model-uuid-002",
    "description": "更新后的描述",
    "name": "文本摘要模型组（已更新）",
    "priority": 1
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateModelGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
