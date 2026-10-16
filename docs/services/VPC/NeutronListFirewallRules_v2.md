# NeutronListFirewallRules

查询提交请求的租户有权限操作的所有网络ACL规则信息。单次查询最多返回2000条数据，超过2000后会返回分页标记。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/fwaas/firewall_rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --action
    optional    string    query    使用action过滤查询网络ACL规则
  --description
    optional    array<string>    query    使用网络ACL规则的description过滤网络ACL规则
  --id
    optional    array<string>    query    使用网络ACL规则ID过滤网络ACL规则
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    array<string>    query    使用网络ACL规则name过滤网络ACL规则
  --tenant_id
    optional    string    query    使用tenant_id过滤查询网络ACL规则
```

## 请求示例

1. 执行 `hcloud VPC NeutronListFirewallRules/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronListFirewallRules/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "action": "value",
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
hcloud VPC NeutronListFirewallRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall_rules.[N].id
    string    功能说明：网络ACL规则的uuid标识。
  firewall_rules.[N].name
    string    功能说明：网络ACL规则名称。
    取值范围：0-255个字符
  firewall_rules.[N].description
    string    功能说明：网络ACL规则描述
    取值范围：0-255个字符长度
  firewall_rules.[N].action
    string    功能说明：对通过网络ACL的流量执行的操作。
    取值范围：DENY（拒绝）/ALLOW（允许）
  firewall_rules.[N].protocol
    string    功能说明：IP协议
    取值范围：支持TCP,UDP,ICMP, ICMPV6或者IP协议号（0-255）
  firewall_rules.[N].ip_version
    integer    功能说明：IP协议版本
    取值范围：Ipv4/Ipv6
  firewall_rules.[N].enabled
    boolean    功能说明：是否使能网络ACL规则。
    取值范围：true/false
  firewall_rules.[N].public
    boolean    功能说明：是否支持跨租户共享
    取值范围：true/false
  firewall_rules.[N].destination_ip_address
    string    功能说明：目的地址或者CIDR。
  firewall_rules.[N].destination_port
    string    功能说明：目的端口号或者一段端口范围。
  firewall_rules.[N].source_ip_address
    string    功能说明：源地址或者CIDR。
  firewall_rules.[N].source_port
    string    功能说明：源端口号或者一段端口范围。
  firewall_rules.[N].tenant_id
    string    功能说明：项目ID
  firewall_rules.[N].project_id
    string    功能说明：项目ID
  firewall_rules_links.[N].href
    string    API链接
  firewall_rules_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall_rules": [
    {
      "action": "deny",
      "description": "",
      "destination_ip_address": null,
      "destination_port": null,
      "enabled": true,
      "firewall_policy_id": "b4f81251-c47a-4fe1-8579-6f9271d015d1",
      "id": "2a193015-4a88-4aa1-84ad-d4955adae707",
      "ip_version": 4,
      "mode": "normal",
      "name": "crhfwruleupdate",
      "position": 1,
      "project_id": "f480f5d250824e5fafedcf05acf1419c",
      "protocol": "tcp",
      "rule_profile": "",
      "shared": false,
      "source_ip_address": null,
      "source_port": null,
      "tenant_id": "f480f5d250824e5fafedcf05acf1419c"
    },
    {
      "action": "deny",
      "description": "update check parameter",
      "destination_ip_address": null,
      "destination_port": "40:60",
      "enabled": false,
      "firewall_policy_id": null,
      "id": "db7a204c-9eb1-40a2-9bd6-ed5cfd3cff32",
      "ip_version": 4,
      "mode": "mix",
      "name": "update_firewall-role-tommy",
      "position": null,
      "protocol": "tcp",
      "rule_profile": "",
      "shared": true,
      "source_ip_address": null,
      "source_port": "20:50",
      "tenant_id": "a1c6f90c94334bd2953d9a61b8031a68"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
