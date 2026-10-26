# ListModelGroups

查询模型组列表，支持模糊搜索。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/model-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    分页大小，默认20。
  --name
    optional    string    query    分组名称（模糊匹配）。
  --offset
    optional    integer    query    偏移量，默认0。
  --status
    optional    string    query    分组状态（draft-草稿，active-活跃，inactive-停用，deprecated-废弃）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListModelGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListModelGroups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListModelGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N].id
    string    模型组id。
  items.[N].name
    string    分组名称。
  items.[N].description
    string    分组描述。
  items.[N].priority
    integer    分组优先级。
  items.[N].default_model_id
    string    默认模型ID。
  items.[N].provider_count
    integer    关联的供应商数量。
  items.[N].resource_count
    integer    关联的应用对象数量（Agent实例+桌面标签）。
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
      "create_time": "2026-05-12T10:00:00Z",
      "default_model_id": "model-uuid-001",
      "description": "用于文本摘要任务的所有可用供应商和模型",
      "id": "group-uuid-001",
      "name": "文本摘要模型组",
      "priority": 0,
      "provider_count": 3,
      "resource_count": 5,
      "update_time": "2026-05-12T10:00:00Z"
    },
    {
      "create_time": "2026-05-12T11:00:00Z",
      "default_model_id": "",
      "description": "代码生成和补全模型",
      "id": "group-uuid-002",
      "name": "代码生成模型组",
      "priority": 1,
      "provider_count": 2,
      "resource_count": 3,
      "update_time": "2026-05-12T11:00:00Z"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
