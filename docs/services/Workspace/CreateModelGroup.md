# CreateModelGroup

新增模型组，支持同时关联供应商。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/model-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    分组名称。
  --description
    optional    string    body    分组描述。
  --provider_ids.[N]
    optional    array<string>    body    初始关联的供应商ID列表（可选）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateModelGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateModelGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "用于文本摘要任务的所有可用供应商和模型",
    "name": "文本摘要模型组",
    "provider_ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateModelGroup --cli-profile=profileName --cli-jsonInput=request.json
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
    string    关联记录id。
  providers.[N].group_id
    string    模型组id。
  providers.[N].provider_id
    string    供应商id。
  providers.[N].create_time
    string    创建时间（ISO8601格式，UTC时区）。
  providers.[N].update_time
    string    更新时间（ISO8601格式，UTC时区）。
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
  "default_model_id": "",
  "description": "用于文本摘要任务的所有可用供应商和模型",
  "id": "group-uuid-001",
  "name": "文本摘要模型组",
  "priority": 0,
  "providers": [
    {
      "create_time": "2026-05-12T10:00:00Z",
      "group_id": "group-uuid-001",
      "id": "gp-uuid-001",
      "provider_id": "provider-uuid-001",
      "update_time": "2026-05-12T10:00:00Z"
    },
    {
      "create_time": "2026-05-12T10:00:00Z",
      "group_id": "group-uuid-001",
      "id": "gp-uuid-002",
      "provider_id": "provider-uuid-002",
      "update_time": "2026-05-12T10:00:00Z"
    }
  ],
  "update_time": "2026-05-12T10:00:00Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
