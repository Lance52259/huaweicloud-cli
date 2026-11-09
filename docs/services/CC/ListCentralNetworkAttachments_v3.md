# ListCentralNetworkAttachments

查询中心网络附件列表，分页查询使用的参数为marker、limit。limit默认值为0，没有指定marker时返回第一条数据。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/attachments`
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
  --attachment_instance_id
    optional    array    query    Attachment实例的ID。
  --attachment_instance_type
    optional    array    query    根据附件类型查询，可查询多个附件类型。
  --id
    optional    array    query    根据ID查询，可查询多个ID。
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

执行 `hcloud CC ListCentralNetworkAttachments/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCentralNetworkAttachments/v3 --skeleton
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
    "attachment_instance_id": [
      "value1"
    ],
    "attachment_instance_type": [
      "available"
    ],
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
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
hcloud CC ListCentralNetworkAttachments/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  central_network_attachments.[N]
    array<string>    中心网络附件详情。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "central_network_attachments": [
    {
      "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attachment_instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attachment_instance_project_id": "XXX",
      "attachment_instance_region_id": "region-abc",
      "attachment_instance_site_code": "site-abc",
      "attachment_instance_type": "GDGW",
      "bandwidth_size": 20,
      "bandwidth_type": "BandwidthPackage",
      "central_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "created_at": "2023-10-09T10:13:57.962Z",
      "description": "description",
      "domain_id": "XXX",
      "enterprise_router_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_project_id": "XXX",
      "enterprise_router_region_id": "region-abc",
      "enterprise_router_site_code": "site-abc",
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "is_frozen": false,
      "name": "name",
      "specification_value": {
        "approved_state": "APPROVING",
        "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "hosted_cloud": "HWCloud",
        "reason": "string"
      },
      "state": "AVAILABLE",
      "updated_at": "2023-10-09T10:13:57.962Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "8EDF12u71N...",
    "previous_marker": "8EDF12u71N..."
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
