# ListModelGroupResources

分页查询模型分组关联的应用对象（Agent实例或桌面标签）。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/model-groups/{{group_id}}/resources`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    模型组id。
  --limit
    optional    integer    query    分页大小，默认20。
  --offset
    optional    integer    query    偏移量，默认0。
  --resource_type
    optional    string    query    资源类型过滤（DESKTOP/DESKTOP_TAG，可选）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListModelGroupResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListModelGroupResources --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "group_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListModelGroupResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N].id
    integer    关联记录id。
  items.[N].resource_type
    string    资源类型（DESKTOP-桌面实例，DESKTOP_TAG-桌面标签）。
  items.[N].resource_id
    string    资源id（Agent实例id或桌面标签id）。
  items.[N].resource_name
    string    资源名称（桌面实例名称或桌面标签key:value格式）。
  items.[N].created_time
    string    关联创建时间（ISO8601格式，UTC时区）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "created_time": "2026-05-12T10:00:00Z",
      "id": 1,
      "resource_id": "agent-instance-001",
      "resource_name": "desktop-001",
      "resource_type": "DESKTOP"
    },
    {
      "created_time": "2026-05-12T11:00:00Z",
      "id": 2,
      "resource_id": "env:production",
      "resource_name": "env:production",
      "resource_type": "DESKTOP_TAG"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
