# ListNatGateways

查询NAT网关列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/nat-gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --created_at
    optional    string    query    公网NAT网关实例的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  --description
    optional    string    query    公网NAT网关实例的描述，长度限制为255。
  --enterprise_project_id
    optional    string    query    企业项目ID。创建公网NAT网关实例时，关联的企业项目ID。
  --id
    optional    string    query    公网NAT网关实例的ID。
  --limit
    optional    integer    query    功能说明：每页返回的个数。取值范围：1~2000。默认值：2000。
  --name
    optional    string    query    公网NAT网关实例的名字，长度限制为64。公网NAT网关实例的名字仅支持数字、字母、_（下划线）、-（中划线）、中文。
  --offset
    optional    integer    query    偏移量，默认0。
  --router_id
    optional    string    query    VPC的id。
  --spec
    optional    array<string>    query    公网NAT网关实例的规格。取值为： "1"：小型，SNAT最大连接数10000；"2"：中型，SNAT最大连接数50000；"3"：大型，SNAT最大连接数200000；"4"：超大型，SNAT最大连接数1000000。
  --status
    optional    array<string>    query    公网NAT网关实例的状态。
    枚举值：
    
    ACTIVE
    PENDING_CREATE
    PENDING_UPDATE
    PENDING_DELETE
    INACTIVE
```

## 请求示例

1. 执行 `hcloud Workspace ListNatGateways --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListNatGateways --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "created_at": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "router_id": "value",
    "spec": [
      "value1"
    ],
    "status": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ListNatGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nat_gateways.[N].id
    string    网关实例的ID。
  nat_gateways.[N].tenant_id
    string    项目的ID。
  nat_gateways.[N].name
    string    公网NAT网关实例的名字，长度限制为64。
  nat_gateways.[N].description
    string    公网NAT网关实例的描述，长度限制为255。
  nat_gateways.[N].spec
    string    公网NAT网关的规格。取值为：“1”：小型，SNAT最大连接数10000；“2”：中型，SNAT最大连接数50000；“3”：大型，SNAT最大连接数200000；“4”：超大型，SNAT最大连接数1000000。
  nat_gateways.[N].status
    string    公网NAT网关实例的状态。
    枚举值：
    ACTIVE
    PENDING_CREATE
    PENDING_UPDATE
    PENDING_DELETE
    INACTIVE
  nat_gateways.[N].admin_state_up
    string    公网NAT网关实例的名字，长度限制为64。
    解冻/冻结状态。取值范围：
    "true"：解冻
    "false"：冻结
  nat_gateways.[N].created_at
    string    公网NAT网关实例的创建时间，遵循UTC时间，格式是yyyy-mm-ddThh:mm:ssZ。
  nat_gateways.[N].router_id
    string    VPC的id。
  nat_gateways.[N].internal_network_id
    string    公网NAT网关下行口（DVR的下一跳）所属的network id。
  nat_gateways.[N].enterprise_project_id
    string    企业项目ID。创建公网NAT网关实例时，关联的企业项目ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "nat_gateways": [
    {
      "admin_state_up": "string",
      "created_at": "string",
      "description": "string",
      "enterprise_project_id": "string",
      "id": "string",
      "internal_network_id": "string",
      "name": "string",
      "router_id": "string",
      "spec": "string",
      "status": "string",
      "tenant_id": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
