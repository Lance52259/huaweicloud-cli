# ListSiteNetworks

查询分支网络列表。
分页查询使用的参数为marker、limit。limit默认值为0，没有指定marker时返回第一条数据。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/dcaas/site-networks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --connection_id.[N]
    optional    array<string>    query    分支连接的ID。
  --enterprise_project_id.[N]
    optional    array<string>    query    根据企业项目ID过滤列表。
  --global_connection_bandwidth_id.[N]
    optional    array<string>    query    根据带宽包ID过滤。
  --global_dc_gateway_id.[N]
    optional    array<string>    query    根据GDW实例ID过滤列表。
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

1. 执行 `hcloud CC ListSiteNetworks/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListSiteNetworks/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "connection_id.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "global_connection_bandwidth_id.[N]": [
      "value1"
    ],
    "global_dc_gateway_id.[N]": [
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
hcloud CC ListSiteNetworks/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1
  },
  "request_id": "0050ea65af7e190d9a791d9e69f28e63",
  "site_networks": [
    {
      "apply_policy_id": "43ad756e-2780-463e-a8ed-27a5bd77b7a7",
      "connections": [
        {
          "bandwidth_size": 20,
          "cross_region_type": "inter-region",
          "edge_pair": [
            {
              "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
              "gateway_type": "GDGW",
              "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
              "project_id": "XXX",
              "region_id": "region-abc",
              "site_code": "region-abc"
            },
            {
              "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
              "gateway_type": "GDGW",
              "id": "1c233723-234c-4b50-8fba-7072b4c6aa11",
              "project_id": "XXX",
              "region_id": "region-abc",
              "site_code": "region-abc"
            }
          ],
          "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
          "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
          "is_bind_bandwidth": false,
          "is_frozen": false,
          "state": "AVAILABLE"
        }
      ],
      "created_at": "2023-10-09T10:15:32.134Z",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
      "name": "er-connection",
      "sites": [
        {
          "gateway_id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
          "gateway_type": "GDGW",
          "project_id": "XXX",
          "region_id": "region-abc",
          "site_code": "region-abc"
        },
        {
          "gateway_id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
          "gateway_type": "GDGW",
          "project_id": "XXX",
          "region_id": "region-abc",
          "site_code": "region-abc"
        }
      ],
      "state": "AVAILABLE",
      "topology": "p2p",
      "updated_at": "2023-10-09T10:15:32.134Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
