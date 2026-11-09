# CreateWorkflowPurchasePool

计费工作流购买资源。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/workflows/{{workflow_id}}/service/packages`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    工作流的ID。
  --order.sku_count
    required    string    body    订阅计数。
  --pool_id
    required    string    body    资源池ID。
  --consume_limit
    optional    integer    body    消费限制。
  --created_at
    optional    string    body    创建时间。
  --current_consume
    optional    integer    body    当前消费。
  --current_date
    optional    string    body    当前时间。
  --limit_enable
    optional    boolean    body    限制开关。
  --order.id
    optional    string    body    订阅ID。
  --order.sku.code
    optional    string    body    计费码。
  --order.sku.period
    optional    string    body    计费时期。
  --order.sku.price
    optional    number    body    价格。
  --order.sku.queries_limit
    optional    integer    body    查询次数。
  --package_id
    optional    string    body    订阅包的UUID。创建时不需要填，由后台自动生成。
  --service_id
    optional    string    body    在线服务ID。
  --status
    optional    string    body    服务包状态。
  --workflow_id
    optional    string    body    Workflow工作流ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateWorkflowPurchasePool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateWorkflowPurchasePool --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "consume_limit": 0,
    "created_at": "string",
    "current_consume": 0,
    "current_date": "string",
    "limit_enable": true,
    "order": {
      "id": "string",
      "sku": {
        "code": "string",
        "period": "string",
        "price": 0,
        "queries_limit": 0
      },
      "sku_count": "string"
    },
    "package_id": "string",
    "pool_id": "string",
    "service_id": "string",
    "status": "string",
    "workflow_id": "string"
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateWorkflowPurchasePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  status
    string    服务包状态。
  pool_id
    string    资源池ID。
  service_id
    string    在线服务ID。
  workflow_id
    string    Workflow工作流ID。
  order.id
    string    订阅ID。
  order.sku.code
    string    计费码。
  order.sku.period
    string    计费时期。
  order.sku.queries_limit
    integer    查询次数。
  order.sku.price
    number    价格。
  order.sku_count
    string    订阅计数。
  consume_limit
    integer    消费限制。
  current_consume
    integer    当前消费。
  current_date
    string    当前时间。
  limit_enable
    boolean    限制开关。
  created_at
    string    创建时间。
  package_id
    string    订阅包的UUID。创建时不需要填，由后台自动生成。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "consume_limit": 1000,
  "created_at": "2022-10-31T21:49:08.9729616+08:00",
  "order": {
    "id": "CS2210201956MBE5Z",
    "sku": {
      "code": "modelarts.dplan.workflow",
      "period": "day",
      "price": 4,
      "queries_limit": 1000
    },
    "sku_count": 1
  },
  "package_id": "33820375-d1bf-4751-93fe-9d0ee7b6829e",
  "pool_id": "pool-9ad2-04f258c84780d5a52f3bc00dc15aa5e7",
  "service_id": "f4e78e17-5af4-4b65-b677-382d0d2e1b84",
  "status": "available",
  "workflow_id": "b0f91eb4-431e-4acd-8d70-ef081435a6d0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
