# ListPrivateNats

查询私网NAT网关实例列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/private-nat/gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --description
    optional    array<string>    query    私网NAT网关实例的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  --enterprise_project_id
    optional    array<string>    query    企业项目ID。创建私网NAT网关实例时，关联的企业项目ID。
  --id
    optional    array<string>    query    私网NAT网关实例的ID。
  --limit
    optional    integer    query    功能说明：每页返回的个数。
    取值范围：1~2000。
    默认值：2000。
  --marker
    optional    string    query    功能说明：分页查询起始的资源ID，为空时查询第一页。
    值从上一次查询的PageInfo中的next_marker或者previous_marker中获取。
  --name
    optional    array<string>    query    私网NAT网关实例的名字。
  --page_reverse
    optional    boolean    query    是否查询前一页。
  --spec
    optional    array<string>    query    私网NAT网关实例的规格。
    取值为：
    - Small：小型
    - Medium：中型
    - Large：大型
    - Extra-large：超大型
    - Extra-xlarge：企业型
  --status
    optional    array<string>    query    私网NAT网关实例的状态。
    取值为：
    - ACTIVE：正常运行
    - FROZEN：冻结
    - INACTIVE：不可用
  --virsubnet_id
    optional    array<string>    query    私网NAT网关实例所属子网的ID。
  --vpc_id
    optional    array<string>    query    私网NAT网关实例所属VPC的ID。
```

## 请求示例

1. 执行 `hcloud NAT ListPrivateNats --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT ListPrivateNats --skeleton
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
    "enterprise_project_id": [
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
    "spec": [
      "value1"
    ],
    "status": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud NAT ListPrivateNats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  gateways.[N].id
    string    私网NAT网关实例的ID。
  gateways.[N].project_id
    string    项目的ID。
  gateways.[N].name
    string    私网NAT网关实例的名字。
  gateways.[N].description
    string    私网NAT网关实例的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  gateways.[N].spec
    string    私网NAT网关实例的规格。
    取值为：
    - Small：小型
    - Medium：中型
    - Large：大型
    - Extra-large：超大型
    - Extra-xlarge：企业型
  gateways.[N].status
    string    私网NAT网关实例的状态。
    取值为：
    - ACTIVE：正常运行
    - FROZEN：冻结
    - INACTIVE：不可用
  gateways.[N].created_at
    string    私网NAT网关实例的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  gateways.[N].updated_at
    string    私网NAT网关实例的更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  gateways.[N].downlink_vpcs.[N].vpc_id
    string    私网NAT网关实例所属VPC的ID。
  gateways.[N].downlink_vpcs.[N].virsubnet_id
    string    私网NAT网关实例所属子网的ID。
  gateways.[N].downlink_vpcs.[N].ngport_ip_address
    string    私网NAT网关的ngport_ip_addrss。
  gateways.[N].tags.[N].key
    string    键。最大长度128个unicode字符。key不能为空。
  gateways.[N].tags.[N].value
    string    值。每个值最大长度255个unicode字符。
  gateways.[N].enterprise_project_id
    string    企业项目ID。
    创建私网NAT网关实例时，关联的企业项目ID。
  gateways.[N].rule_max
    integer    最大规则数。
  gateways.[N].transit_ip_pool_size_max
    integer    中转ip池大小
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
  "gateways": [
    {
      "created_at": "2019-04-22T08:47:13",
      "description": "private-nat-gateway-description1",
      "downlink_vpcs": [
        {
          "ngport_ip_address": "10.0.0.17",
          "virsubnet_id": "373979ee-f4f0-46c5-80e3-0fbf72646b70",
          "vpc_id": "3cb66d44-9f75-4237-bfff-e37b14d23ad2"
        }
      ],
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "id": "14338426-6afe-4019-996b-3a9525296e11",
      "name": "private-nat-gateway-name1",
      "project_id": "70505c941b9b4dfd82fd351932328a2f",
      "rule_max": 20,
      "spec": "Small",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "transit_ip_pool_size_max": 1,
      "updated_at": "2019-04-22T08:47:13"
    },
    {
      "created_at": "2019-04-22T09:06:54",
      "description": "private-nat-gateway-description2",
      "downlink_vpcs": [
        {
          "ngport_ip_address": "10.0.0.18",
          "virsubnet_id": "373979ee-f4f0-46c5-80e3-0fbf72646b70",
          "vpc_id": "3cb66d44-9f75-4237-bfff-e37b14d23ad2"
        }
      ],
      "enterprise_project_id": "2759da7b-8015-404c-ae0a-a389007b0e2a",
      "id": "65995b8e-dcb7-4ab4-9931-bc3c95beec0a",
      "name": "private-nat-gateway-name2",
      "project_id": "70505c941b9b4dfd82fd351932328a2f",
      "rule_max": 20,
      "spec": "Small",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        }
      ],
      "transit_ip_pool_size_max": 1,
      "updated_at": "2019-04-22T09:06:54"
    }
  ],
  "page_info": {
    "current_count": 2,
    "previous_marker": "14338426-6afe-4019-996b-3a9525296e11"
  },
  "request_id": "a7b00469-5a31-4274-bb10-59167243383e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
