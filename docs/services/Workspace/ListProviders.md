# ListProviders

获取供应商列表，支持分页和多维度筛选。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/model-providers`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    optional    string    query    按分组筛选（关联查询）。
  --limit
    optional    integer    query    每页数量，默认10，最大100。
  --name
    optional    string    query    名称模糊搜索。
  --offset
    optional    integer    query    偏移量，默认0。
  --provider_type
    optional    string    query    供应商类型筛选。
  --status
    optional    string    query    状态筛选（connected-已连接，disconnected-已断开，unverified-未验证）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListProviders --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListProviders --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "group_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "provider_type": "value",
    "status": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListProviders --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N].id
    string    供应商id。
  items.[N].provider_name
    string    供应商名称。
  items.[N].provider_type
    string    供应商类型。
  items.[N].provider_id
    string    供应商id。
  items.[N].base_url
    string    供应商base_url。
  items.[N].connection_status
    string    连接状态（connected/disconnected/unverified）。
  items.[N].model_count
    integer    下属模型数量。
  items.[N].group_count
    integer    关联的模型分组数量。
  items.[N].last_verify_time
    string    最后一次验证时间。
  items.[N].create_time
    string    创建时间（ISO8601格式，UTC时区）。
  items.[N].update_time
    string    更新时间（ISO8601格式，UTC时区）。
  items.[N].is_builtin
    boolean    是否为内置供应商。
  items.[N].api_type
    string    API协议类型（OpenAI/Anthropic）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "api_type": "OpenAI",
      "base_url": "https://api-ap-southeast-1.modelarts-maas.com/v2",
      "connection_status": "connected",
      "create_time": "2026-05-12T10:00:00Z",
      "group_count": 3,
      "id": "provider-uuid-001",
      "is_builtin": true,
      "last_verify_time": "2026-05-12T14:30:00Z",
      "model_count": 12,
      "provider_id": "provider-uuid-001",
      "provider_name": "华为云MAAS",
      "provider_type": "hw_maas",
      "update_time": "2026-05-12T14:30:00Z"
    },
    {
      "api_type": "OpenAI",
      "base_url": "https://api.openai.com/v2",
      "connection_status": "connected",
      "create_time": "2026-05-12T09:00:00Z",
      "group_count": 1,
      "id": "provider-uuid-002",
      "is_builtin": false,
      "last_verify_time": "2026-05-12T14:00:00Z",
      "model_count": 5,
      "provider_id": "provider-uuid-002",
      "provider_name": "OpenAI",
      "provider_type": "openai",
      "update_time": "2026-05-12T14:00:00Z"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
