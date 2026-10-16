# ListTransitIps

查询中转IP列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/private-nat/transit-ips`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    array<string>    query    企业项目ID。创建中转IP时，关联的企业项目ID。
  --gateway_id
    optional    array<string>    query    中转IP绑定的私网NAT网关实例的ID。
  --id
    optional    array<string>    query    中转IP的ID。
  --ip_address
    optional    array<string>    query    中转IP地址。
  --limit
    optional    integer    query    功能说明：每页返回的个数。
    取值范围：1~2000。
    默认值：2000。
  --marker
    optional    string    query    功能说明：分页查询起始的资源ID，为空时查询第一页。
    值从上一次查询的PageInfo中的next_marker或者previous_marker中获取。
  --network_interface_id
    optional    array<string>    query    中转IP的网络接口ID。
  --page_reverse
    optional    boolean    query    是否查询前一页。
  --transit_subnet_id
    optional    array<string>    query    中转子网的ID。
  --virsubnet_id
    optional    array<string>    query    当前租户子网的ID。
```

## 请求示例

1. 执行 `hcloud NAT ListTransitIps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT ListTransitIps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "gateway_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_address": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "network_interface_id": [
      "value1"
    ],
    "page_reverse": true,
    "transit_subnet_id": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud NAT ListTransitIps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  transit_ips.[N].id
    string    中转IP的ID。
  transit_ips.[N].project_id
    string    项目的ID。
  transit_ips.[N].network_interface_id
    string    中转IP的网络接口ID。
  transit_ips.[N].ip_address
    string    中转IP的地址。
  transit_ips.[N].created_at
    string    中转IP的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ
  transit_ips.[N].updated_at
    string    中转IP的更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ
  transit_ips.[N].virsubnet_id
    string    当前租户子网的ID。取值约束：与transit_subnet_id参数二选一。默认空字符串。
  transit_ips.[N].tags.[N].key
    string    键。最大长度128个unicode字符。key不能为空。
  transit_ips.[N].tags.[N].value
    string    值。每个值最大长度255个unicode字符。
  transit_ips.[N].gateway_id
    string    中转IP绑定的私网NAT网关实例的ID。
  transit_ips.[N].enterprise_project_id
    string    企业项目ID。创建中转IP时，关联的企业项目ID。
  transit_ips.[N].status
    string    私网NAT中转IP的状态。
    取值为：
    - ACTIVE：正常运行
    - FROZEN：冻结
    - INACTIVE：不可用
  page_info.next_marker
    string    分页查询结果中最后一条记录的ID。通常用于查询下一页。
  page_info.previous_marker
    string    分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
  page_info.current_count
    integer    分页查询资源时，本页的实例的个数。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "56a18bb5-5861-4eaf-a284-b7fbdaf6502f,"
  },
  "request_id": "747a911c17067a39692f75ac146fb47e",
  "transit_ips": [
    {
      "created_at": "2019-04-29T03:41:59",
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "gateway_id": "521bb3d9-8bed-4c6c-9ee8-669bd0620f76",
      "id": "3faa719d-6d18-4ccb-a5c7-33e65a09663e",
      "ip_address": "192.168.1.68",
      "network_interface_id": "c91c43fb-8d66-48df-bfa9-b89053ac3737",
      "project_id": "da261828016849188f4dcc2ef94d9da9",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "updated_at": "2019-04-29T03:41:59",
      "virsubnet_id": "49ee5fb5-75bf-4320-946e-b21ef4c9c9c1"
    },
    {
      "created_at": "2019-04-29T02:16:09",
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "gateway_id": "521bb3d9-8bed-4c6c-9ee8-669bd0620f76",
      "id": "a2845109-3b2f-4627-b08f-09a726c0a6e7",
      "ip_address": "192.168.1.68",
      "network_interface_id": "adebbdca-8c26-4c14-b34f-3f53cd2c42f2",
      "project_id": "da261828016849188f4dcc2ef94d9da9",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "updated_at": "2019-04-29T02:16:09",
      "virsubnet_id": "333e5fb5-75bf-4320-946e-b21ef4c9c2g5"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
