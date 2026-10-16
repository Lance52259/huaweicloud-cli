# NeutronListFirewallPolicies

查询提交请求的租户有权限操作的所有网络ACL策略信息。单次查询最多返回2000条数据，超过2000后会返回分页标记。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/fwaas/firewall_policies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --description
    optional    array<string>    query    使用网络ACL策略描述过滤查询网络ACL策略
  --id
    optional    array<string>    query    使用网络ACL策略ID过滤网络ACL策略
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    array<string>    query    使用name过滤网络ACL策略
  --tenant_id
    optional    string    query    使用tenant_id过滤查询网络ACL策略
```

## 请求示例

1. 执行 `hcloud VPC NeutronListFirewallPolicies/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronListFirewallPolicies/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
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
    "tenant_id": "value"
  }
}
```

```bash
hcloud VPC NeutronListFirewallPolicies/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall_policies.[N].audited
    boolean    审计标记。
  firewall_policies.[N].description
    string    网络ACL防火墙策略描述。
  firewall_policies.[N].firewall_rules.[N]
    array<string>    策略引用的网络ACL防火墙规则链。
  firewall_policies.[N].id
    string    网络ACL防火墙策略uuid标识。
  firewall_policies.[N].name
    string    网络ACL防火墙策略名称。
  firewall_policies.[N].public
    boolean    是否支持跨租户共享。
  firewall_policies.[N].tenant_id
    string    项目ID
  firewall_policies.[N].project_id
    string    项目ID
  firewall_policies_links.[N].href
    string    API链接
  firewall_policies_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall_policies": [
    {
      "audited": false,
      "description": "",
      "firewall_rules": [
        "6c6803e0-ca8c-4aa9-afb3-4f89275b6c32"
      ],
      "id": "6b70e321-0c21-4b83-bb8a-a886d1414a5f",
      "name": "fwp1",
      "project_id": "23c8a121505047b6869edf39f3062712",
      "public": false,
      "tenant_id": "23c8a121505047b6869edf39f3062712"
    },
    {
      "audited": false,
      "description": "",
      "firewall_rules": [
        "6c6803e0-ca8c-4aa9-afb3-4f89275b6c32"
      ],
      "id": "fce92002-5a15-465d-aaca-9b44453bb738",
      "name": "fwp2",
      "public": false,
      "tenant_id": "23c8a121505047b6869edf39f3062712"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
