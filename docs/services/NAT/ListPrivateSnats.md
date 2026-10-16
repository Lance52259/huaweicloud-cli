# ListPrivateSnats

查询SNAT规则列表。

- 云服务：NAT（NAT）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/private-nat/snat-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cidr
    optional    array<string>    query    规则匹配的CIDR。
  --description
    optional    array<string>    query    SNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  --enterprise_project_id
    optional    array<string>    query    企业项目ID。创建SNAT规则时，关联的企业项目ID。
  --gateway_id
    optional    array<string>    query    私网NAT网关实例的ID。
  --id
    optional    array<string>    query    SNAT规则的ID。
  --limit
    optional    integer    query    功能说明：每页返回的个数。
    取值范围：1~2000。
    默认值：2000。
  --marker
    optional    string    query    功能说明：分页查询起始的资源ID，为空时查询第一页。
    值从上一次查询的PageInfo中的next_marker或者previous_marker中获取。
  --page_reverse
    optional    boolean    query    是否查询前一页。
  --transit_ip_address
    optional    array<string>    query    中转IP地址。
  --transit_ip_id
    optional    array<string>    query    中转IP的ID。
  --virsubnet_id
    optional    array<string>    query    规则匹配的子网的ID。
```

## 请求示例

1. 执行 `hcloud NAT ListPrivateSnats --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud NAT ListPrivateSnats --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cidr": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "gateway_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "page_reverse": true,
    "transit_ip_address": [
      "value1"
    ],
    "transit_ip_id": [
      "value1"
    ],
    "virsubnet_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud NAT ListPrivateSnats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  snat_rules.[N].id
    string    SNAT规则的ID。
  snat_rules.[N].project_id
    string    项目的ID。
  snat_rules.[N].gateway_id
    string    私网NAT网关实例的ID。
  snat_rules.[N].cidr
    string    功能说明：规则匹配的CIDR。
    取值约束：
    - 与virsubnet_id参数二选一。
    - cidr不能与已有snat规则的网段相同。
  snat_rules.[N].virsubnet_id
    string    功能说明：规则匹配的子网的ID。
    取值约束：与cidr参数二选一。
  snat_rules.[N].description
    string    SNAT规则的描述。长度范围小于等于255个字符，不能包含“<”和“>”。
  snat_rules.[N].transit_ip_associations.[N].transit_ip_id
    string    中转IP的ID。
  snat_rules.[N].transit_ip_associations.[N].transit_ip_address
    string    中转IP地址。
  snat_rules.[N].created_at
    string    SNAT规则的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  snat_rules.[N].updated_at
    string    SNAT规则的更新时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  snat_rules.[N].enterprise_project_id
    string    企业项目id
  snat_rules.[N].status
    string    私网NAT的SNAT规则状态。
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
    "next_marker": "af4dbb83-7ca0-4ed1-b28b-668c1f9c6b81",
    "previous_marker": "8a522ff9-8158-494b-83cd-533b045700e6"
  },
  "request_id": "69806207-62e3-4950-b463-ff5c1779b714",
  "snat_rules": [
    {
      "cidr": "",
      "created_at": "2019-10-22T03:33:07",
      "description": "snat rule description",
      "gateway_id": "80da6f26-94eb-4537-97f0-5a56f4d04cfb",
      "id": "8a522ff9-8158-494b-83cd-533b045700e6",
      "project_id": "cfa563efb77d4b6d9960781d82530fd8",
      "status": "ACTIVE",
      "transit_ip_associations": [
        {
          "transit_ip_address": "172.20.1.98",
          "transit_ip_id": "bbe7c2e7-3bad-445b-a067-b30acce66053"
        }
      ],
      "updated_at": "2019-10-22T03:33:07",
      "virsubnet_id": "95df1b88-d9bc-4edd-a808-a771dd4ded32"
    },
    {
      "cidr": "",
      "created_at": "2019-10-22T03:31:19",
      "description": "snat rule description",
      "gateway_id": "80da6f26-94eb-4537-97f0-5a56f4d04cfb",
      "id": "af4dbb83-7ca0-4ed1-b28b-668c1f9c6b81",
      "project_id": "cfa563efb77d4b6d9960781d82530fd8",
      "status": "ACTIVE",
      "transit_ip_associations": [
        {
          "transit_ip_address": "172.20.1.10",
          "transit_ip_id": "36a3049a-1682-48b3-b1cf-cb986a3350ef"
        }
      ],
      "updated_at": "2019-10-22T03:31:19",
      "virsubnet_id": "5b9ea497-727d-4ad0-a99e-3984b3f5aaed"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
