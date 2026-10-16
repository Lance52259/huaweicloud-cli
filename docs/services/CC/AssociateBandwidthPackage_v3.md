# AssociateBandwidthPackage

将带宽包实例绑定到云连接实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/bandwidth-packages/{{id}}/associate`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
  --bandwidth_package.resource_id
    required    string    body    带宽包实例绑定的资源ID。
  --bandwidth_package.resource_type
    required    string    body    带宽包实例绑定的资源类型。
    cloud_connection: 云连接实例。
```

## 请求示例

1. 执行 `hcloud CC AssociateBandwidthPackage/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC AssociateBandwidthPackage/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bandwidth_package": {
      "resource_id": "value",
      "resource_type": "value"
    }
  },
  "path": {
    "domain_id": "value",
    "id": "value"
  }
}
```

```bash
hcloud CC AssociateBandwidthPackage/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "bandwidth_package": {
    "admin_state_up": true,
    "bandwidth": 5,
    "billing_mode": "5",
    "charge_mode": "bandwidth",
    "created_at": "2023-09-20T08:37:15Z",
    "description": "",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "XXXXX",
    "interflow_mode": "Area",
    "local_area_id": "Chinese-Mainland",
    "name": "test_bwp_name",
    "order_id": "",
    "product_id": "",
    "project_id": "XXX",
    "remote_area_id": "Chinese-Mainland",
    "resource_id": "XXX",
    "resource_type": "cloud_connection",
    "spec_code": "bandwidth.cmtocm",
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2023-09-20T08:37:15Z"
  },
  "request_id": "39421c95a1d4308d964180f5d51d2f3c"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
