# NeutronUpdateFirewallGroup

更新网络ACL组。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v2.0/fwaas/firewall_groups/{{firewall_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --firewall_group_id
    required    string    path    网络ACL防火墙组ID
  --firewall_group.admin_state_up
    optional    boolean    body    网络ACL防火墙是否受管理员控制。
  --firewall_group.description
    optional    string    body    功能说明：网络ACL防火墙组描述
    取值范围：最长255个字符
  --firewall_group.egress_firewall_policy_id
    optional    string    body    出方向网络ACL防火墙策略。
  --firewall_group.ingress_firewall_policy_id
    optional    string    body    入方向网络ACL防火墙策略。
  --firewall_group.name
    optional    string    body    功能说明：网络ACL防火墙组名称
    取值范围：最长255个字符
  --firewall_group.ports.[N]
    optional    array<string>    body    功能说明：网络ACL防火墙组绑定的端口列表
    约束：必须为分布式router的端口id
```

## 请求示例

1. 执行 `hcloud VPC NeutronUpdateFirewallGroup/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronUpdateFirewallGroup/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "firewall_group": {
      "admin_state_up": true,
      "description": "value",
      "egress_firewall_policy_id": "value",
      "ingress_firewall_policy_id": "value",
      "name": "value",
      "ports": [
        {}
      ]
    }
  },
  "path": {
    "firewall_group_id": "value"
  }
}
```

```bash
hcloud VPC NeutronUpdateFirewallGroup/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall_group.id
    string    功能说明：网络ACL组的ID
  firewall_group.name
    string    功能说明：网络ACL组名称
    取值范围：0-255个字符
  firewall_group.description
    string    功能说明：网络ACL组描述
    取值范围：0-255个字符
  firewall_group.admin_state_up
    boolean    网络ACL防火墙是否受管理员控制。
  firewall_group.egress_firewall_policy_id
    string    功能说明：出方向网络ACL策略ID
  firewall_group.ingress_firewall_policy_id
    string    功能说明：入方向网络ACL策略ID
  firewall_group.ports.[N]
    array<string>    取值范围：网络ACL组绑定的端口列表
  firewall_group.public
    boolean    功能说明：是否支持跨租户共享
    取值范围：true/false
  firewall_group.status
    string    功能说明：网络ACL组状态
  firewall_group.tenant_id
    string    功能说明：网络ACL组所属项目ID
  firewall_group.project_id
    string    功能说明：网络ACL组所属项目ID
  firewall_group.created_at
    string    功能说明：资源创建时间，UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  firewall_group.updated_at
    string    功能说明：资源更新时间，UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall_group": {
    "admin_state_up": true,
    "description": "",
    "egress_firewall_policy_id": "53f36c32-db25-4856-a0ba-e605fd88c5e9",
    "id": "0415f554-26ed-44e7-a881-bdf4e6216e38",
    "ingress_firewall_policy_id": "afc52ce9-5305-4ec9-9feb-44feb8330341",
    "name": "",
    "ports": [
      "c133f2bf-6937-4416-bb17-012e1be5cd2d"
    ],
    "public": false,
    "status": "PENDING_UPDATE",
    "tenant_id": "23c8a121505047b6869edf39f3062712"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
