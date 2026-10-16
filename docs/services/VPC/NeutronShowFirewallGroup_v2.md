# NeutronShowFirewallGroup

查询特定网络ACL组详情。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/fwaas/firewall_groups/{{firewall_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --firewall_group_id
    required    string    path    网络ACL防火墙组ID
```

## 请求示例

```bash
hcloud VPC NeutronShowFirewallGroup/v2 --cli-profile=profileName --firewall_group_id=value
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
    "created_at": "2018-09-12T08:24:14",
    "description": "test",
    "egress_firewall_policy_id": null,
    "id": "a504a4cf-9300-40e0-b2d4-649bd157c55a",
    "ingress_firewall_policy_id": "fed2d88f-d0e7-4cc5-bd7e-c495f67037b6",
    "name": "bobby_fwg1",
    "ports": [
      "16e6d779-15e9-48fb-abc5-b86457792a15"
    ],
    "public": false,
    "status": "ACTIVE",
    "tenant_id": "23c8a121505047b6869edf39f3062712",
    "updated_at": "2018-09-12T08:24:14"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
