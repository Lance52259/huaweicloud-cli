# ListCentralNetworkAttachments

查询中心网络附件列表，分页查询使用的参数为marker、limit。limit默认值为0，没有指定marker时返回第一条数据。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/attachments`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --central_network_id
    required    string    path    中心网络的ID。
  --domain_id
    required    string    path    账号ID。
  --attachment_instance_id.[N]
    optional    array<string>    query    Attachment实例的ID。
  --attachment_instance_type.[N]
    optional    array<string>    query    根据附件类型查询，可查询多个附件类型。
  --id.[N]
    optional    array<string>    query    根据ID查询，可查询多个ID。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --name.[N]
    optional    array<string>    query    根据名称查询，可查询多个名称。
  --sort_dir
    optional    string    query    指定排序是升序还是降序（asc为升序，desc为降序）。
  --sort_key
    optional    string    query    排序字段。
  --state.[N]
    optional    array<string>    query    根据状态查询，可查询多个状态。
```

## 请求示例

1. 执行 `hcloud CC ListCentralNetworkAttachments/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCentralNetworkAttachments/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  },
  "query": {
    "attachment_instance_id.[N]": [
      "value1"
    ],
    "attachment_instance_type.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "state.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CC ListCentralNetworkAttachments/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
