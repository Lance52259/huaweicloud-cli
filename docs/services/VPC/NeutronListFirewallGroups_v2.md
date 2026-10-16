# NeutronListFirewallGroups

查询提交请求的租户有权限操作的所有网络ACL组信息。单次查询最多返回2000条数据，超过2000后会返回分页标记。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/fwaas/firewall_groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --description
    optional    array<string>    query    使用description过滤ACL组
  --egress_firewall_policy_id
    optional    string    query    使用出方向的网络ACL策略过滤查询网络ACL组
  --id
    optional    array<string>    query    使用id过滤网络ACL组
  --ingress_firewall_policy_id
    optional    string    query    使用入方向的网络ACL策略ID过滤网络ACL组
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    array<string>    query    使用name过滤ACL组
```

## 请求示例

1. 执行 `hcloud VPC NeutronListFirewallGroups/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronListFirewallGroups/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "description": [
      "value1"
    ],
    "egress_firewall_policy_id": "value",
    "id": [
      "value1"
    ],
    "ingress_firewall_policy_id": "value",
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ]
  }
}
```

```bash
hcloud VPC NeutronListFirewallGroups/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall_groups.[N].id
    string    功能说明：网络ACL组的ID
  firewall_groups.[N].name
    string    功能说明：网络ACL组名称
    取值范围：0-255个字符
  firewall_groups.[N].description
    string    功能说明：网络ACL组描述
    取值范围：0-255个字符
  firewall_groups.[N].admin_state_up
    boolean    网络ACL防火墙是否受管理员控制。
  firewall_groups.[N].egress_firewall_policy_id
    string    功能说明：出方向网络ACL策略ID
  firewall_groups.[N].ingress_firewall_policy_id
    string    功能说明：入方向网络ACL策略ID
  firewall_groups.[N].ports.[N]
    array<string>    取值范围：网络ACL组绑定的端口列表
  firewall_groups.[N].public
    boolean    功能说明：是否支持跨租户共享
    取值范围：true/false
  firewall_groups.[N].status
    string    功能说明：网络ACL组状态
  firewall_groups.[N].tenant_id
    string    功能说明：网络ACL组所属项目ID
  firewall_groups.[N].project_id
    string    功能说明：网络ACL组所属项目ID
  firewall_groups.[N].created_at
    string    功能说明：资源创建时间，UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  firewall_groups.[N].updated_at
    string    功能说明：资源更新时间，UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  firewall_groups_links.[N].href
    string    API链接
  firewall_groups_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall_groups": [
    {
      "admin_state_up": true,
      "created_at": "2018-09-12T08:24:14",
      "description": "",
      "egress_firewall_policy_id": null,
      "id": "cd600d47-0045-483f-87a1-5041ae2f513b",
      "ingress_firewall_policy_id": null,
      "name": "",
      "ports": [],
      "public": false,
      "status": "INACTIVE",
      "tenant_id": "23c8a121505047b6869edf39f3062712",
      "updated_at": "2018-09-12T08:24:14"
    },
    {
      "admin_state_up": true,
      "created_at": "2018-09-12T08:24:14",
      "description": "",
      "egress_firewall_policy_id": "d939df29-fe76-4089-90c3-3778e4d53141",
      "id": "ca971b45-70ce-4879-9734-b6cac1d00845",
      "ingress_firewall_policy_id": "d939df29-fe76-4089-90c3-3778e4d53141",
      "name": "fwg-1475475043",
      "ports": [],
      "public": false,
      "status": "INACTIVE",
      "tenant_id": "0af57070695044ea9a70f04779e6aa1f",
      "updated_at": "2018-09-12T08:24:14"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
