# UpdateCentralNetworkConnection

更新中心网络连接接口（仅支持更新带宽）。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/connections/{{connection_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --connection_id
    required    string    path    中心网络连接ID。
  --domain_id
    required    string    path    账号ID。
  --central_network_connection.bandwidth_type
    required    string    body    带宽类型包括：
    - BandwidthPackage (按带宽计费，需要绑定全域互联带宽，并指定分配带宽大小)
    - TestBandwidth (不收费的测试带宽，仅保留最小带宽，用于测试跨地域连通性）
  --central_network_connection.bandwidth_size
    optional    integer    body    带宽值，单位Mbps。
  --central_network_connection.global_connection_bandwidth_id
    optional    string    body    全域互联带宽ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC UpdateCentralNetworkConnection/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC UpdateCentralNetworkConnection/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "central_network_connection": {
      "bandwidth_size": 20,
      "bandwidth_type": "BandwidthPackage",
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
    }
  },
  "path": {
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "connection_id": [
      "9b49602e-efab-4f9f-8348-8ce5ce5701df"
    ],
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC UpdateCentralNetworkConnection/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  request_id
    string    请求ID。
  central_network_connection.id
    string    实例ID。
  central_network_connection.name
    string    实例名称。
  central_network_connection.description
    string    实例描述。不支持 <>。
  central_network_connection.domain_id
    string    实例所属账号ID。
  central_network_connection.enterprise_project_id
    string    实例所属企业项目ID。
  central_network_connection.central_network_id
    string    中心网络ID。
  central_network_connection.central_network_plane_id
    string    中心网络平面ID。
  central_network_connection.global_connection_bandwidth_id
    string    全域互联带宽ID。
  central_network_connection.bandwidth_type
    string    带宽类型包括：
    - BandwidthPackage (按带宽计费，需要绑定全域互联带宽，并指定分配带宽大小)
    - TestBandwidth (不收费的测试带宽，仅保留最小带宽，用于测试跨地域连通性）
  central_network_connection.bandwidth_size
    integer    带宽值，单位Mbps。
  central_network_connection.state
    string    中心网络连接状态。
    - AVAILABLE (可用)
    - CREATING (创建中)
    - UPDATING (更新中)
    - DELETING (删除中)
    - FREEZING (冻结中)
    - UNFREEZING (解冻中)
    - RECOVERING (恢复中)
    - FAILED (失败)
    - DELETED (已删除)
    - APPROVING (审批中)
    - APPROVED (已审批)
    - UNAPPROVED (审批未通过)
  central_network_connection.is_frozen
    boolean    是否冻结。
  central_network_connection.connection_type
    string    中心网络连接类型定义：
    - ER-ER (ER-ER Connection)
    - ER-GDGW (ER-GDGW Attachment Connection)
    - ER-ER_ROUTE_TABLE (ER-ER_ROUTE_TABLE Attachment Connection)
  central_network_connection.connection_point_pair.[N]
    array<string>    中心网络连接点定义。
  central_network_connection.index
    integer    多连接index编码。
  central_network_connection.created_at
    string    实例创建时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
  central_network_connection.updated_at
    string    实例更新时间。UTC时间格式，yyyy-MM-ddTHH:mm:ss。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "central_network_connection": {
    "bandwidth_type": "TestBandwidth",
    "central_network_id": "43ad756e-2780-463e-a8ed-27a5bd77b7a7",
    "central_network_plane_id": "238f60d5-ed1a-4508-8473-45509c530c8f",
    "connection_point_pair": [
      {
        "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
        "instance_id": "d238dd85-f769-485b-aa05-d20e1d3889df",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc",
        "type": "ER"
      },
      {
        "id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
        "instance_id": "96abbb18-4a77-4103-aa8e-b1c836154282",
        "project_id": "XXX",
        "region_id": "region-abc",
        "site_code": "region-abc",
        "type": "ER"
      }
    ],
    "connection_type": "ER-ER",
    "created_at": "2023-10-09T08:02:43.31Z",
    "domain_id": "XXX",
    "enterprise_project_id": "0",
    "id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
    "is_frozen": false,
    "name": "er-connection",
    "state": "UPDATING",
    "updated_at": "2023-10-09T08:02:43.307Z"
  },
  "request_id": "e108915cd5de228ef252be95ce6ef2c2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
