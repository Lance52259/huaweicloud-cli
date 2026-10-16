# CreateResourcePackagesOrder

创建资源包订单。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/resource-packages/order`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_packages.[N].desktop_resource_spec_code
    required    string    body    桌面产品编码。
  --resource_packages.[N].resource_package_name
    required    string    body    资源包名称。
  --resource_packages.[N].resource_spec_code
    required    string    body    资源包产品编码。
  --enterprise_project_id
    optional    string    body    企业项目ID，上传则指定企业项目，不上传则表示所有企业项目。
  --extend_param.is_auto_pay
    optional    string    body    是否自动付款。true:自动支付; false：不自动支付;默认false。
  --resource_packages.[N].effective_time
    optional    string    body    生效时间，格式：yyyy-MM-ddTHH:mm:ssZ（2025-04-12T17:30:00Z）。
  --resource_packages.[N].is_auto_renew
    optional    integer    body    是否自动续订。
  --resource_size
    optional    integer    body    购买资源包数量。
```

## 请求示例

1. 执行 `hcloud Workspace CreateResourcePackagesOrder --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateResourcePackagesOrder --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "enterprise_project_id": "value",
    "extend_param": {
      "is_auto_pay": "value"
    },
    "resource_packages": [
      {
        "desktop_resource_spec_code": "value",
        "effective_time": "value",
        "is_auto_renew": 1,
        "resource_package_name": "value",
        "resource_spec_code": "value"
      }
    ],
    "resource_size": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateResourcePackagesOrder --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  order_id
    string    订单号，下单成功时返回订单ID。
  job_id
    string    任务id，下单成功时返回的任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
