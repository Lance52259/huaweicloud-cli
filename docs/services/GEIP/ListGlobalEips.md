# ListGlobalEips

查询全域弹性公网IP列表

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/global-eips`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --access_site.[N]
    optional    array<string>    query    -
  --associate_instance_info.instance_id.[N]
    optional    array<string>    query    -
  --associate_instance_info.instance_site.[N]
    optional    array<string>    query    -
  --associate_instance_info.instance_type.[N]
    optional    array<string>    query    -
  --associate_instance_info.project_id.[N]
    optional    array<string>    query    -
  --associate_instance_info.public_border_group.[N]
    optional    array<string>    query    -
  --associate_instance_info.region.[N]
    optional    array<string>    query    -
  --associate_instance_info.service_id.[N]
    optional    array<string>    query    -
  --associate_instance_info.service_type.[N]
    optional    array<string>    query    -
  --enterprise_project_id.[N]
    optional    array<string>    query    -
  --fields.[N]
    optional    array<string>    query    -
  --freezen.[N]
    optional    array<boolean>    query    -
  --gcb_bandwidth_is_null.[N]
    optional    array<boolean>    query    -
  --geip_pool_name.[N]
    optional    array<string>    query    -
  --id.[N]
    optional    array<string>    query    -
  --internet_bandwidth_id.[N]
    optional    array<string>    query    -
  --internet_bandwidth_is_null.[N]
    optional    array<boolean>    query    -
  --ip_address.[N]
    optional    array<string>    query    -
  --ip_version.[N]
    optional    array<integer>    query    -
  --ipv6_address.[N]
    optional    array<string>    query    -
  --isp.[N]
    optional    array<string>    query    -
  --limit
    optional    integer    query    每页条数
  --marker
    optional    string    query    分页起始点
  --name.[N]
    optional    array<string>    query    -
  --name_like
    optional    string    query    -
  --offset
    optional    integer    query    分页起始点
  --page_reverse
    optional    boolean    query    翻页方向
  --polluted.[N]
    optional    array<boolean>    query    -
  --sort_dir.[N]
    optional    array<string>    query    排序的方向，倒序或者正序
  --sort_key.[N]
    optional    array<string>    query    按照sort_key指定的字段排序
  --status.[N]
    optional    array<string>    query    -
  --tags.[N]
    optional    array<string>    query    -
```

## 请求示例

1. 执行 `hcloud GEIP ListGlobalEips --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GEIP ListGlobalEips --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "access_site.[N]": [
      "value1"
    ],
    "associate_instance_info.instance_id.[N]": [
      "value1"
    ],
    "associate_instance_info.instance_site.[N]": [
      "value1"
    ],
    "associate_instance_info.instance_type.[N]": [
      "value1"
    ],
    "associate_instance_info.project_id.[N]": [
      "value1"
    ],
    "associate_instance_info.public_border_group.[N]": [
      "value1"
    ],
    "associate_instance_info.region.[N]": [
      "value1"
    ],
    "associate_instance_info.service_id.[N]": [
      "value1"
    ],
    "associate_instance_info.service_type.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "fields.[N]": [
      "value1"
    ],
    "freezen.[N]": [
      "value1"
    ],
    "gcb_bandwidth_is_null.[N]": [
      "value1"
    ],
    "geip_pool_name.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "internet_bandwidth_id.[N]": [
      "value1"
    ],
    "internet_bandwidth_is_null.[N]": [
      "value1"
    ],
    "ip_address.[N]": [
      "value1"
    ],
    "ip_version.[N]": [
      "value1"
    ],
    "ipv6_address.[N]": [
      "value1"
    ],
    "isp.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "name_like": "value",
    "offset": 1,
    "page_reverse": true,
    "polluted.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "status.[N]": [
      "value1"
    ],
    "tags.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud GEIP ListGlobalEips --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "global_eips": [
    {
      "access_site": "cn-south-odin",
      "associate_instance_info": null,
      "created_at": "2023-12-11T09:44:44Z",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "freezen": false,
      "freezen_info": null,
      "geip_pool_name": "cn-south-odin",
      "global_connection_bandwidth_info": null,
      "id": "393f69a0-e007-45ee-89f0-872d11620f31",
      "internet_bandwidth_info": {
        "id": "63d8437d-e0b4-4704-967c-1bc74e5926ef",
        "size": 100
      },
      "ip_address": "10.83.68.92",
      "ip_version": 4,
      "ipv6_address": null,
      "is_pre_paid": false,
      "isp": "BGP",
      "name": "geip-f833",
      "polluted": false,
      "status": "idle",
      "tags": [
        {
          "key": "tag1",
          "value": "tom"
        }
      ],
      "updated_at": "2023-12-11T09:44:45Z"
    },
    {
      "access_site": "cn-south-odin",
      "associate_instance_info": {
        "instance_id": "3f1fd413-2e66-4c85-927d-bb23b128b78b",
        "instance_site": "cn-south-odin",
        "instance_type": "ECS",
        "project_id": "cb576f8cf0df40b8bb6cea0a1765c569",
        "public_border_group": "center",
        "region": "cn-southwest-242",
        "service_id": null,
        "service_type": null
      },
      "created_at": "2023-06-28T07:42:52Z",
      "description": null,
      "domain_id": "f35feb8670a94a04a08d6628e0d5165b",
      "enterprise_project_id": 0,
      "freezen": false,
      "freezen_info": null,
      "geip_pool_name": "cn-south-odin",
      "global_connection_bandwidth_info": {
        "admin_state": "normal",
        "dscp": 26,
        "gcb_id": "76a7b5c4-bb1f-4a25-afa4-d389176707c0",
        "gcb_type": "Region",
        "size": 300,
        "sla_level": "Au"
      },
      "id": "3f706cda-46f9-44b9-ac69-57013c912e62",
      "internet_bandwidth_info": {
        "id": "ba2edc2b-84c4-4df6-8900-6e6d0df4189e",
        "size": 10
      },
      "ip_address": "10.83.68.160",
      "ip_version": 4,
      "ipv6_address": null,
      "is_pre_paid": false,
      "isp": "BGP",
      "name": "AA-0002",
      "polluted": false,
      "status": "inuse",
      "tags": [],
      "updated_at": "2023-07-26T09:12:11Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "393f69a0-e007-45ee-89f0-872d11620f31"
  },
  "request_id": "da346cb858ae8d335a6f6b45edbc4836"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
