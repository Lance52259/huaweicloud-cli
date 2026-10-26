# CreateInterRegionBandwidth

创建域间带宽实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/inter-region-bandwidths`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --inter_region_bandwidth
    required    object    body    -
  --inter_region_bandwidth.bandwidth
    required    integer    body    域间带宽值。
  --inter_region_bandwidth.bandwidth_package_id
    required    string    body    带宽包实例ID。
  --inter_region_bandwidth.cloud_connection_id
    required    string    body    云连接实例ID。
  --inter_region_bandwidth.inter_region_ids.[N]
    required    array<string>    body    域间RegionID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateInterRegionBandwidth/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateInterRegionBandwidth/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "inter_region_bandwidth": {
      "bandwidth": 1,
      "bandwidth_package_id": "value",
      "cloud_connection_id": "value",
      "inter_region_ids": [
        {}
      ]
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateInterRegionBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "inter_region_bandwidth": {
    "bandwidth": 5,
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
    "updated_at": "2023-09-20T11:41:53Z"
  },
  "request_id": "fd403735e22a5213845afbf69425a976"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
