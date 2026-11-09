# UpdateInterRegionBandwidth

更新域间带宽实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/ccaas/inter-region-bandwidths/{{id}}`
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
  --inter_region_bandwidth.bandwidth
    required    integer    body    域间带宽值。
```

## 请求示例

```bash
hcloud CC UpdateInterRegionBandwidth/v3 --cli-profile=profileName --domain_id=value --id=value --inter_region_bandwidth.bandwidth=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  inter_region_bandwidth.id
    string    实例ID。
  inter_region_bandwidth.name
    string    实例名称。
  inter_region_bandwidth.description
    string    实例描述。不支持 <>。
  inter_region_bandwidth.domain_id
    string    实例所属账号ID。
  inter_region_bandwidth.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  inter_region_bandwidth.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  inter_region_bandwidth.cloud_connection_id
    string    云连接实例ID。
  inter_region_bandwidth.bandwidth_package_id
    string    带宽包实例ID。
  inter_region_bandwidth.inter_regions.[N]
    array<string>    域间实例信息。
  inter_region_bandwidth.bandwidth
    integer    带宽值，单位Mbps。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "inter_region_bandwidth": {
    "bandwidth": 10,
    "bandwidth_package_id": "XXX",
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T11:41:53Z",
    "description": "",
    "domain_id": "XXX",
    "id": "XXX",
    "inter_regions": [
      {
        "id": "XXX",
        "local_region_id": "region_a",
        "project_id": "",
        "remote_region_id": "region_b"
      },
      {
        "id": "XXX",
        "local_region_id": "region_b",
        "project_id": "",
        "remote_region_id": "region_a"
      }
    ],
    "name": "",
    "updated_at": "2023-09-20T11:45:53Z"
  },
  "request_id": "fd403735e22a5213845afbf69425a976"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
