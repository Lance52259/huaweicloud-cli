# ListCentralNetworkConnections

查询中心网络连接列表接口。
分页查询使用的参数为marker、limit。limit默认值为0，没有指定marker时返回第一条数据。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/connections`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
  --bandwidth_type
    optional    string    query    根据带宽类型查询。带宽类型包括：
    - BandwidthPackage (按带宽计费，需要绑定全域互联带宽，并指定分配带宽大小)
    - TestBandwidth (不收费的测试带宽，仅保留最小带宽，用于测试跨地域连通性）
  --connection_type
    optional    string    query    连接类型，支持。
  --global_connection_bandwidth_id
    optional    array    query    根据带宽包ID过滤。
  --id
    optional    array    query    根据ID查询，可查询多个ID。
  --is_cross_region
    optional    boolean    query    是否跨地域。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --name
    optional    array    query    根据名称查询，可查询多个名称。
  --sort_dir
    optional    string    query    指定排序是升序还是降序（asc为升序，desc为降序）。
  --sort_key
    optional    string    query    排序字段。
  --state
    optional    array    query    根据状态查询，可查询多个状态。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListCentralNetworkConnections/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCentralNetworkConnections/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "bandwidth_type": "value",
    "connection_type": "value",
    "global_connection_bandwidth_id": [
      "cb2c2ae5-cbda-476b-8243-01c09973552f"
    ],
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
    ],
    "is_cross_region": [
      true,
      false
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name": [
      "name"
    ],
    "sort_dir": "asc",
    "sort_key": "id",
    "state": [
      "available"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListCentralNetworkConnections/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  page_info.next_marker
    string    向后分页标识符。
  page_info.previous_marker
    string    向前分页标识符。
  page_info.current_count
    integer    当前列表中资源数量。
  central_network_connections.[N]
    array<string>    中心网络连接。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "central_network_connections": [
    {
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
      "state": "AVAILABLE",
      "updated_at": "2023-10-09T08:02:43.307Z"
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "0050ea65af7e190d9a791d9e69f28e63"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
