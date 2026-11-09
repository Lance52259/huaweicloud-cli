# ListCloudConnectionDcAttachments

查询云连接的专线网关连接列表。
分页查询使用的参数为marker、limit。limit默认值为0，没有指定marker时返回第一条数据。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/dc-attachments`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --cloud_connection_id
    required    string    path    云连接的ID。
  --domain_id
    required    string    path    账号ID。
  --id
    optional    array    query    根据ID查询，可查询多个ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --sort_dir
    optional    string    query    指定排序是升序还是降序（asc为升序，desc为降序）。
  --sort_key
    optional    string    query    排序字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CC ListCloudConnectionDcAttachments/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCloudConnectionDcAttachments/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "cloud_connection_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "sort_dir": "asc",
    "sort_key": "id"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CC ListCloudConnectionDcAttachments/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  dc_attachments.[N]
    array<string>    云连接DC网关附件详情。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dc_attachments": [
    {
      "bandwidth_size": 20,
      "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "cloud_connection_region_id": "cn-north-4",
      "cloud_connection_site_code": "cn-north-4",
      "created_at": "2024-06-05T07:08:09.479Z",
      "dc_gateway_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "dc_gateway_peer_link_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "dc_gateway_project_id": "32f7402e18154ce5861c9989df956394",
      "dc_gateway_region_id": "cn-north-4",
      "dc_gateway_site_code": "cn-north-bj4",
      "dc_gateway_type": "gdgw",
      "description": "description",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "global_connection_bandwidth_id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name",
      "state": "AVAILABLE",
      "updated_at": "2024-06-05T07:08:09.479Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "previous_marker": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
