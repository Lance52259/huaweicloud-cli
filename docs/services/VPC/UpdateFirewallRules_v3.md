# UpdateFirewallRules

网络ACL更新规则

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/vpc/firewalls/{{firewall_id}}/update-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --firewall_id
    required    string    path    网络ACL唯一标识
  --dry_run
    optional    boolean    body    功能说明：是否只预检此次请求
    取值范围：
    -true：发送检查请求，不会更新网络ACL规则。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应码202。
    -false（默认值）：发送正常请求，并直接更新网络ACL规则。
  --firewall.egress_rules.[N].action
    optional    string    body    功能说明：ACL规则对流量执行的操作放通或拒绝
    取值范围：allow放通；deny拒绝
  --firewall.egress_rules.[N].description
    optional    string    body    功能说明：ACL规则描述信息
    取值范围：0-255个字符
    约束：不能包含“<”和“>”。
  --firewall.egress_rules.[N].destination_address_group_id
    optional    string    body    功能说明：ACL规则的目的地址组ID
    约束：destination_ip_address和destination_address_group_id不能同时设置
  --firewall.egress_rules.[N].destination_ip_address
    optional    string    body    功能说明：ACL规则目的IP地址或者CIDR
    约束：destination_ip_address和destination_address_group_id不能同时设置
  --firewall.egress_rules.[N].destination_port
    optional    string    body    功能说明：ACL规则的目的端口
    取值范围：支持端口号，一段端口范围，多个以逗号分隔
    约束：支持的端口组的数量默认为20
  --firewall.egress_rules.[N].enabled
    optional    boolean    body    功能说明：是否启用ACL规则。
    取值范围：true，表示启用；false，表示停用。
    默认值：true。
  --firewall.egress_rules.[N].id
    optional    string    body    功能说明：ACL规则唯一标识
    取值范围：合法UUID的字符串
  --firewall.egress_rules.[N].ip_version
    optional    integer    body    功能说明：ACL规则的ip版本
    取值范围：4, 表示ipv4；6, 表示ipv6
  --firewall.egress_rules.[N].name
    optional    string    body    功能说明：ACL规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --firewall.egress_rules.[N].protocol
    optional    string    body    功能说明：ACL规则协议
    取值范围：支持tcp,udp,icmp,icmpv6或者协议号（0-255），any表示全部协议
  --firewall.egress_rules.[N].source_address_group_id
    optional    string    body    功能说明：ACL规则的源地址组ID
    约束：source_ip_address和source_address_group_id不能同时设置
  --firewall.egress_rules.[N].source_ip_address
    optional    string    body    功能说明：ACL规则源IP地址或者CIDR
    约束：source_ip_address和source_address_group_id不能同时设置
  --firewall.egress_rules.[N].source_port
    optional    string    body    功能说明：ACL规则的源端口
    取值范围：支持端口号，一段端口范围，多个以逗号分隔
    约束：支持的端口组的数量默认为20
  --firewall.ingress_rules.[N].action
    optional    string    body    功能说明：ACL规则对流量执行的操作放通或拒绝
    取值范围：allow放通；deny拒绝
  --firewall.ingress_rules.[N].description
    optional    string    body    功能说明：ACL规则描述信息
    取值范围：0-255个字符
    约束：不能包含“<”和“>”。
  --firewall.ingress_rules.[N].destination_address_group_id
    optional    string    body    功能说明：ACL规则的目的地址组ID
    约束：destination_ip_address和destination_address_group_id不能同时设置
  --firewall.ingress_rules.[N].destination_ip_address
    optional    string    body    功能说明：ACL规则目的IP地址或者CIDR
    约束：destination_ip_address和destination_address_group_id不能同时设置
  --firewall.ingress_rules.[N].destination_port
    optional    string    body    功能说明：ACL规则的目的端口
    取值范围：支持端口号，一段端口范围，多个以逗号分隔
    约束：支持的端口组的数量默认为20
  --firewall.ingress_rules.[N].enabled
    optional    boolean    body    功能说明：是否启用ACL规则。
    取值范围：true，表示启用；false，表示停用。
    默认值：true。
  --firewall.ingress_rules.[N].id
    optional    string    body    功能说明：ACL规则唯一标识
    取值范围：合法UUID的字符串
  --firewall.ingress_rules.[N].ip_version
    optional    integer    body    功能说明：ACL规则的ip版本
    取值范围：4, 表示ipv4；6, 表示ipv6
  --firewall.ingress_rules.[N].name
    optional    string    body    功能说明：ACL规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --firewall.ingress_rules.[N].protocol
    optional    string    body    功能说明：ACL规则协议
    取值范围：支持tcp,udp,icmp,icmpv6或者协议号（0-255），any表示全部协议
  --firewall.ingress_rules.[N].source_address_group_id
    optional    string    body    功能说明：ACL规则的源地址组ID
    约束：source_ip_address和source_address_group_id不能同时设置
  --firewall.ingress_rules.[N].source_ip_address
    optional    string    body    功能说明：ACL规则源IP地址或者CIDR
    约束：source_ip_address和source_address_group_id不能同时设置
  --firewall.ingress_rules.[N].source_port
    optional    string    body    功能说明：ACL规则的源端口
    取值范围：支持端口号，一段端口范围，多个以逗号分隔
    约束：支持的端口组的数量默认为20
```

## 请求示例

1. 执行 `hcloud VPC UpdateFirewallRules/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC UpdateFirewallRules/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "firewall": {
      "egress_rules": [
        {
          "action": "value",
          "description": "value",
          "destination_address_group_id": "value",
          "destination_ip_address": "value",
          "destination_port": "value",
          "enabled": true,
          "id": "value",
          "ip_version": 1,
          "name": "value",
          "protocol": "value",
          "source_address_group_id": "value",
          "source_ip_address": "value",
          "source_port": "value"
        }
      ],
      "ingress_rules": [
        {
          "action": "value",
          "description": "value",
          "destination_address_group_id": "value",
          "destination_ip_address": "value",
          "destination_port": "value",
          "enabled": true,
          "id": "value",
          "ip_version": 1,
          "name": "value",
          "protocol": "value",
          "source_address_group_id": "value",
          "source_ip_address": "value",
          "source_port": "value"
        }
      ]
    }
  },
  "path": {
    "firewall_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud VPC UpdateFirewallRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall.id
    string    功能说明：ACL唯一标识
    取值范围：合法UUID的字符串
  firewall.name
    string    功能说明：ACL名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  firewall.description
    string    功能说明：ACL描述信息
    取值范围：0-255个字符
    约束：不能包含“<”和“>”。
  firewall.project_id
    string    功能说明：资源所属项目ID
  firewall.created_at
    string    功能说明：ACL创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss；系统自动生成
  firewall.updated_at
    string    功能描述：ACL最近一次更新资源的时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss；系统自动生成
  firewall.admin_state_up
    boolean    功能说明：ACL是否开启
    取值范围：true表示ACL开启；false表示ACL关闭
  firewall.status
    string    功能说明：网络ACL的状态
  firewall.enterprise_project_id
    string    功能说明：ACL企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  firewall.tags.[N].key
    string    功能说明：标签键
    约束：同一资源的key值不能重复。
  firewall.tags.[N].value
    string    功能说明：标签值
  firewall.associations.[N].virsubnet_id
    string    功能说明：ACL绑定的子网ID
  firewall.ingress_rules.[N].id
    string    功能说明：ACL规则唯一标识
    取值范围：合法UUID的字符串
  firewall.ingress_rules.[N].name
    string    功能说明：ACL规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  firewall.ingress_rules.[N].description
    string    功能说明：ACL规则描述信息
    取值范围：0-255个字符
    约束：不能包含“<”和“>”。
  firewall.ingress_rules.[N].action
    string    功能说明：ACL规则对流量执行的操作放通或拒绝
    取值范围：allow放通；deny拒绝
  firewall.ingress_rules.[N].protocol
    string    功能说明：ACL规则协议
    取值范围：支持TCP,UDP,ICMP, ICMPV6或者IP协议号（0-255）
  firewall.ingress_rules.[N].ip_version
    integer    功能说明：ACL规则的ip版本
    取值范围：4, 表示ipv4；6, 表示ipv6
  firewall.ingress_rules.[N].source_ip_address
    string    功能说明：ACL规则源IP地址或者CIDR
    约束：source_ip_address和source_address_group_id不能同时设置
  firewall.ingress_rules.[N].destination_ip_address
    string    功能说明：ACL规则目的IP地址或者CIDR
    约束：destination_ip_address和destination_address_group_id不能同时设置
  firewall.ingress_rules.[N].source_port
    string    功能说明：ACL规则的源端口
    取值范围：支持端口号，一段端口范围，多个以逗号分隔
    约束：支持的端口组的数量默认为20
  firewall.ingress_rules.[N].destination_port
    string    功能说明：ACL规则的目的端口
    取值范围：支持端口号，一段端口范围，多个以逗号分隔
    约束：支持的端口组的数量默认为20
  firewall.ingress_rules.[N].source_address_group_id
    string    功能说明：ACL规则的源地址组ID
    约束：source_ip_address和source_address_group_id不能同时设置
  firewall.ingress_rules.[N].destination_address_group_id
    string    功能说明：ACL规则的目的地址组ID
    约束：destination_ip_address和destination_address_group_id不能同时设置
  firewall.ingress_rules.[N].enabled
    boolean    功能说明：是否启用ACL规则。
    取值范围：true，表示启用；false，表示停用。
    默认值：true。
  firewall.egress_rules.[N].id
    string    功能说明：ACL规则唯一标识
    取值范围：合法UUID的字符串
  firewall.egress_rules.[N].name
    string    功能说明：ACL规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  firewall.egress_rules.[N].description
    string    功能说明：ACL规则描述信息
    取值范围：0-255个字符
    约束：不能包含“<”和“>”。
  firewall.egress_rules.[N].action
    string    功能说明：ACL规则对流量执行的操作放通或拒绝
    取值范围：allow放通；deny拒绝
  firewall.egress_rules.[N].protocol
    string    功能说明：ACL规则协议
    取值范围：支持TCP,UDP,ICMP, ICMPV6或者IP协议号（0-255）
  firewall.egress_rules.[N].ip_version
    integer    功能说明：ACL规则的ip版本
    取值范围：4, 表示ipv4；6, 表示ipv6
  firewall.egress_rules.[N].source_ip_address
    string    功能说明：ACL规则源IP地址或者CIDR
    约束：source_ip_address和source_address_group_id不能同时设置
  firewall.egress_rules.[N].destination_ip_address
    string    功能说明：ACL规则目的IP地址或者CIDR
    约束：destination_ip_address和destination_address_group_id不能同时设置
  firewall.egress_rules.[N].source_port
    string    功能说明：ACL规则的源端口
    取值范围：支持端口号，一段端口范围，多个以逗号分隔
    约束：支持的端口组的数量默认为20
  firewall.egress_rules.[N].destination_port
    string    功能说明：ACL规则的目的端口
    取值范围：支持端口号，一段端口范围，多个以逗号分隔
    约束：支持的端口组的数量默认为20
  firewall.egress_rules.[N].source_address_group_id
    string    功能说明：ACL规则的源地址组ID
    约束：source_ip_address和source_address_group_id不能同时设置
  firewall.egress_rules.[N].destination_address_group_id
    string    功能说明：ACL规则的目的地址组ID
    约束：destination_ip_address和destination_address_group_id不能同时设置
  firewall.egress_rules.[N].enabled
    boolean    功能说明：是否启用ACL规则。
    取值范围：true，表示启用；false，表示停用。
    默认值：true。
  firewall.type
    string    参数解释：
    网络ACL支持绑定的子网类型。
    取值范围：
    normal：默认值，表示网络ACL支持绑定普通子网。
    CloudDCN：表示网络ACL支持绑定CloudDCN子网。
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall": {
    "admin_state_up": true,
    "associations": [
      {
        "virsubnet_id": "8359e5b0-353f-4ef3-a071-98e67a34a143"
      }
    ],
    "created_at": "2022-04-07T07:30:46",
    "description": "network_acl_test1",
    "egress_rules": [
      {
        "action": "allow",
        "description": "network_acl_rule test",
        "destination_address_group_id": null,
        "destination_ip_address": "192.168.6.0/24",
        "destination_port": "40-60,70-90",
        "enabled": true,
        "id": "f9a7731d-5bd9-4250-a524-b9a076fd5629",
        "ip_version": "4",
        "name": "network_acl_rule test",
        "protocol": "tcp",
        "source_address_group_id": null,
        "source_ip_address": "192.168.3.0/24",
        "source_port": "30-40,60-90"
      }
    ],
    "enterprise_project_id": "158ad39a-dab7-45a3-9b5a-2836b3cf93f9",
    "id": "e9a7731d-5bd9-4250-a524-b9a076fd5629",
    "ingress_rules": [
      {
        "action": "allow",
        "description": "network_acl_rule test2",
        "destination_address_group_id": null,
        "destination_ip_address": "192.168.6.0/24",
        "destination_port": "40-60,70-90",
        "enabled": true,
        "id": "e9a7731d-5bd9-4250-a524-b9a076fd5629",
        "ip_version": "4",
        "name": "network_acl_rule test2",
        "protocol": "tcp",
        "source_address_group_id": null,
        "source_ip_address": "192.168.3.0/24",
        "source_port": "30-40,60-90"
      }
    ],
    "name": "network_acl_test1",
    "project_id": "9476ea5a8a9849c38358e43c0c3a9e12",
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2022-04-07T07:30:46"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
