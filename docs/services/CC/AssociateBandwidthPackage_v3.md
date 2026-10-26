# AssociateBandwidthPackage

将带宽包实例绑定到云连接实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/bandwidth-packages/{{id}}/associate`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --id
    required    string    path    实例ID。
  --bandwidth_package
    required    object    body    -
  --bandwidth_package.resource_id
    required    string    body    带宽包实例绑定的资源ID。
  --bandwidth_package.resource_type
    required    string    body    带宽包实例绑定的资源类型。
    cloud_connection: 云连接实例。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC AssociateBandwidthPackage/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC AssociateBandwidthPackage/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC AssociateBandwidthPackage/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
