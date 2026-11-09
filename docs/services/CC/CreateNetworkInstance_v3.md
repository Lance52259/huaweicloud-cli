# CreateNetworkInstance

创建网络实例。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/ccaas/network-instances`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID。
  --network_instance.cidrs.[N]
    required    array<string>    body    网络实例发布的网段路由列表。
  --network_instance.cloud_connection_id
    required    string    body    云连接实例ID。
  --network_instance.instance_id
    required    string    body    网络实例（VPC，VGW）的ID。
  --network_instance.project_id
    required    string    body    实例所属项目ID。
  --network_instance.region_id
    required    string    body    RegionID。
  --network_instance.type
    required    string    body    添加到云连接网络实例的类型，有效值：
    - vpc：虚拟私有云。
    - vgw：虚拟网关。
  --network_instance.description
    optional    string    body    实例描述。不支持 <>。
  --network_instance.instance_domain_id
    optional    string    body    网络实例（VPC，VGW）所属账号ID。
  --network_instance.name
    optional    string    body    实例名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC CreateNetworkInstance/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC CreateNetworkInstance/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "network_instance": {
      "cidrs": [
        {}
      ],
      "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "description": "description",
      "instance_domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name",
      "project_id": "32f7402e18154ce5861c9989df956394",
      "region_id": "region-abc",
      "type": "vpc"
    }
  },
  "path": {
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC CreateNetworkInstance/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID。
  network_instance.id
    string    实例ID。
  network_instance.name
    string    实例名称。
  network_instance.description
    string    实例描述。不支持 <>。
  network_instance.domain_id
    string    实例所属账号ID。
  network_instance.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  network_instance.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  network_instance.cloud_connection_id
    string    云连接实例ID。
  network_instance.instance_id
    string    网络实例（VPC，VGW）的ID。
  network_instance.instance_domain_id
    string    网络实例（VPC，VGW）所属账号ID。
  network_instance.region_id
    string    RegionID。
  network_instance.project_id
    string    实例所属项目ID。
  network_instance.status
    string    网络实例的状态。
    - ACTIVE：处理成功。
    - PENDING：处理中。
    - ERROR：处理失败。
  network_instance.type
    string    网络实例的类型。
    - vpc：虚拟私有云。
    - vgw：虚拟网关。
  network_instance.cidrs.[N]
    array<string>    网络实例发布的网段路由列表。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "network_instance": {
    "cidrs": [
      "192.168.1.0/24"
    ],
    "cloud_connection_id": "XXX",
    "created_at": "2023-09-20T09:33:15Z",
    "description": "",
    "domain_id": "XXX",
    "id": "XXX",
    "instance_domain_id": "",
    "instance_id": "XXX",
    "name": "",
    "project_id": "XXX",
    "region_id": "region-abc",
    "status": "ACTIVE",
    "type": "vpc",
    "updated_at": "2023-09-20T09:33:16Z"
  },
  "request_id": "c8fe3d71352e273915bfbd74ce58368a"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
