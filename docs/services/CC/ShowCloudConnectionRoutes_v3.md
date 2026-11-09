# ShowCloudConnectionRoutes

查询云连接路由条目列表。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cloud-connection-routes/{{id}}`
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
```

## 请求示例

```bash
hcloud CC ShowCloudConnectionRoutes/v3 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  cloud_connection_route.id
    string    实例ID。
  cloud_connection_route.cloud_connection_id
    string    云连接实例ID。
  cloud_connection_route.domain_id
    string    实例所属账号ID。
  cloud_connection_route.instance_id
    string    网络实例（VPC，VGW）的ID。
  cloud_connection_route.project_id
    string    实例所属项目ID。
  cloud_connection_route.region_id
    string    RegionID。
  cloud_connection_route.destination
    string    目的地址。
  cloud_connection_route.type
    string    路由条目下一跳指向的网络实例的类型。
    - VPC：虚拟私有云。
    - VGW：虚拟网关。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_connection_route": {
    "cloud_connection_id": "XXX",
    "destination": "192.168.1.0/24",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_id": "XXX",
    "project_id": "XXX",
    "region_id": "region-abc",
    "type": "vpc"
  },
  "request_id": "844d75196c487081d2a32187ea9d3757"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
