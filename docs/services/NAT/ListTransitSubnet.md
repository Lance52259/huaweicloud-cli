# ListTransitSubnet

查询中转子网列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/private-nat/transit-subnets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    array<string>    query    中转子网的描述
  --id
    optional    array<string>    query    中转子网的ID
  --limit
    optional    integer    query    功能说明：每页返回的个数。 取值范围：1~2000。 默认值：2000
  --marker
    optional    string    query    功能说明：分页查询起始的资源ID，为空时查询第一页。 值从上一次查询的PageInfo中的next_marker或者previous_marker中获取
  --name
    optional    array<string>    query    中转子网的名字
  --page_reverse
    optional    boolean    query    是否查询前一页
  --status
    optional    array<string>    query    中转子网状态。
    取值范围：
    - ACTIVE： 当前资源状态正常。
    - INACTIVE： 不可用。
  --virsubnet_id
    optional    array<string>    query    中转子网的子网ID
  --virsubnet_project_id
    optional    array<string>    query    中转子网的子网所属项目的ID
  --vpc_id
    optional    array<string>    query    中转子网的子网所属的VPC的ID
```

## 请求示例

1. 执行 `hcloud NAT ListTransitSubnet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT ListTransitSubnet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "description": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "status": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ],
    "virsubnet_project_id": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud NAT ListTransitSubnet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  transit_subnets.[N].id
    string    中转子网的ID
  transit_subnets.[N].name
    string    中转子网的名称
  transit_subnets.[N].description
    string    中转子网的描述
  transit_subnets.[N].virsubnet_project_id
    string    中转子网的子网所属的项目ID
  transit_subnets.[N].project_id
    string    项目ID
  transit_subnets.[N].vpc_id
    string    中转子网的子网所属VPC的ID
  transit_subnets.[N].virsubnet_id
    string    中转子网的子网ID
  transit_subnets.[N].cidr
    string    中转子网的子网网段
  transit_subnets.[N].type
    string    中转子网类型。取值范围：VPC
  transit_subnets.[N].status
    string    中转子网状态。
    取值范围：
    - ACTIVE： 当前资源状态正常。
    - INACTIVE： 不可用。
  transit_subnets.[N].ip_count
    integer    当前中转子网下已分配的中转子网IP数量。
  transit_subnets.[N].created_at
    string    中转子网创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  transit_subnets.[N].updated_at
    string    中转子网更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  transit_subnets.[N].tags.[N].key
    string    键。最大长度128个unicode字符。key不能为空。
  transit_subnets.[N].tags.[N].value
    string    值。每个值最大长度255个unicode字符。
  request_id
    string    请求ID。
  page_info.next_marker
    string    分页查询结果中最后一条记录的ID。通常用于查询下一页。
  page_info.previous_marker
    string    分页查询结果中第一条记录的ID。通常用于配合page_reverse=true查询上一页。
  page_info.current_count
    integer    分页查询资源时，本页的实例的个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "14338426-6afe-4019-996b-018008113013"
  },
  "request_id": "a7b00469-5a31-4274-bb10-59167243383e",
  "transit_subnets": [
    {
      "cidr": "192.168.1.0/24",
      "created_at": "2021-07-01T09:15:54Z",
      "description": "transit-subnet-description",
      "id": "48b55781-306c-4a90-9cc0-d376337fae4f",
      "ip_count": 0,
      "name": "transit-subnet_t1",
      "project_id": "aea5011c0bc2454d8645a560345da810",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "type": "VPC",
      "updated_at": "2021-04-01T09:15:54Z",
      "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "virsubnet_project_id": "aea5011c0bc2454d8645a560345da810",
      "vpc_id": "f9169a4f-5f0a-41ce-b2a3-834c15b038c2"
    },
    {
      "cidr": "192.168.2.0/24",
      "created_at": "2021-07-01T09:15:54Z",
      "description": "transit-subnet-description",
      "id": "500caad8-5023-11f0-8369-02421d92b15b",
      "ip_count": 0,
      "name": "transit-subnet_t2",
      "project_id": "aea5011c0bc2454d8645a560345da810",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key2",
          "value": "value2"
        }
      ],
      "type": "VPC",
      "updated_at": "2021-04-01T09:15:54Z",
      "virsubnet_id": "2759da7b-8015-404c-ae0a-a389007b0e2d",
      "virsubnet_project_id": "aea5011c0bc2454d8645a560345da810",
      "vpc_id": "f9169a4f-5f0a-41ce-b2a3-834c15b038c2"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
