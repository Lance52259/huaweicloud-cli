# ListFirewall

查询防火墙列表。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/firewalls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    1.取值范围：0~intmax
    2.功能说明：每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源id，为空时为查询第一页
```

## 请求示例

```bash
hcloud VPC ListFirewall/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall.[N].admin_state_up
    boolean    取值范围：true（开启），false（关闭）功能说明：防火墙的使能开关约束：默认为true
  firewall.[N].description
    string    取值范围：0-1024个字符功能说明：防火墙描述
  firewall.[N].egress_firewall_policy.[N].name
    string    防火墙策略名称
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].action
    string    功能说明：策略是否允许
    取值范围：allow,deny，reject
    约束：默认为deny
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].description
    string    功能说明：防火墙规则描述
    取值范围：0-255个字符,不支持<>
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].destination_ip_address
    string    功能说明：目的地IP地址，IPV4或IPV6或CIDR
    约束：与destination_address_group_id属性互斥
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].destination_port
    string    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：目的地端口范围
    约束：与destination_multiport属性互斥
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].enabled
    boolean    功能说明：防火墙使能开关
    取值范围：true：开启，false：关闭
    约束：默认true
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].id
    string    功能说明：防火墙规则ID
    约束：operate_type取值为delete或modify时，该属性必填
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].name
    string    功能说明：防火墙规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、（中划线）、.（点）
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].protocol
    string    功能说明：IP协议
    取值范围：icmp,tcp,udp,icmpv6,null
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].source_ip_address
    string    功能说明：源IP地址，IPV4或IPV6或CIDR
    约束：与source_address_group_id属性互斥
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].source_port
    string    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：源端口范围
    约束：与source_multiport属性互斥
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].ip_version
    integer    取值范围：4、6功能说明：IP协议版本约束：默认4
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].operate_type
    string    功能说明：操作模式
    取值范围：add：添加/插入规则 delete：删除规则 modify：修改规则
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].source_multiport
    string    功能说明：源端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与source_port属性互斥，使用source_multiport会将source_port原有值覆盖
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].destination_multiport
    string    功能说明：目的端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与destination_port属性互斥，使用destination_multiport会将destination_port原有值覆盖
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].source_address_group_id
    string    功能说明：源地址组ID
    取值范围：可用的地址组资源的ID
    约束：与source_ip_address属性互斥，使用source_address_group_id会覆盖原有source_ip_address值
  firewall.[N].egress_firewall_policy.[N].firewall_rules.[N].destination_address_group_id
    string    功能说明：目的地址组ID
    取值范围：可用的地址组资源的ID
    约束：与destination_ip_address属性互斥，使用destination_address_group_id会覆盖原有destination_ip_address值
  firewall.[N].egress_firewall_policy.[N].tenant_id
    string    项目ID.
  firewall.[N].egress_firewall_policy.[N].description
    string    防火墙策略描述信息.
  firewall.[N].egress_firewall_policy.[N].shared
    boolean    仅限管理员，指示此网络是否在所有项目之间共享
  firewall.[N].egress_firewall_policy.[N].audited
    boolean    每次更改防火墙策略或其关联规则时，API都会将此属性设置为false。要审核策略，请将此属性显式设置为true。
  firewall.[N].egress_firewall_policy.[N].id
    string    防火墙策略ID.
  firewall.[N].ingress_firewall_policy.[N].name
    string    防火墙策略名称
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].action
    string    功能说明：策略是否允许
    取值范围：allow,deny，reject
    约束：默认为deny
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].description
    string    功能说明：防火墙规则描述
    取值范围：0-255个字符,不支持<>
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].destination_ip_address
    string    功能说明：目的地IP地址，IPV4或IPV6或CIDR
    约束：与destination_address_group_id属性互斥
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].destination_port
    string    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：目的地端口范围
    约束：与destination_multiport属性互斥
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].enabled
    boolean    功能说明：防火墙使能开关
    取值范围：true：开启，false：关闭
    约束：默认true
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].id
    string    功能说明：防火墙规则ID
    约束：operate_type取值为delete或modify时，该属性必填
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].name
    string    功能说明：防火墙规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、（中划线）、.（点）
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].protocol
    string    功能说明：IP协议
    取值范围：icmp,tcp,udp,icmpv6,null
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].source_ip_address
    string    功能说明：源IP地址，IPV4或IPV6或CIDR
    约束：与source_address_group_id属性互斥
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].source_port
    string    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：源端口范围
    约束：与source_multiport属性互斥
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].ip_version
    integer    取值范围：4、6功能说明：IP协议版本约束：默认4
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].operate_type
    string    功能说明：操作模式
    取值范围：add：添加/插入规则 delete：删除规则 modify：修改规则
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].source_multiport
    string    功能说明：源端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与source_port属性互斥，使用source_multiport会将source_port原有值覆盖
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].destination_multiport
    string    功能说明：目的端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与destination_port属性互斥，使用destination_multiport会将destination_port原有值覆盖
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].source_address_group_id
    string    功能说明：源地址组ID
    取值范围：可用的地址组资源的ID
    约束：与source_ip_address属性互斥，使用source_address_group_id会覆盖原有source_ip_address值
  firewall.[N].ingress_firewall_policy.[N].firewall_rules.[N].destination_address_group_id
    string    功能说明：目的地址组ID
    取值范围：可用的地址组资源的ID
    约束：与destination_ip_address属性互斥，使用destination_address_group_id会覆盖原有destination_ip_address值
  firewall.[N].ingress_firewall_policy.[N].tenant_id
    string    项目ID.
  firewall.[N].ingress_firewall_policy.[N].description
    string    防火墙策略描述信息.
  firewall.[N].ingress_firewall_policy.[N].shared
    boolean    仅限管理员，指示此网络是否在所有项目之间共享
  firewall.[N].ingress_firewall_policy.[N].audited
    boolean    每次更改防火墙策略或其关联规则时，API都会将此属性设置为false。要审核策略，请将此属性显式设置为true。
  firewall.[N].ingress_firewall_policy.[N].id
    string    防火墙策略ID.
  firewall.[N].id
    string    功能说明：uuid形式的一个资源标识
  firewall.[N].name
    string    取值范围：0-255个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）功能说明：防火墙名称
  firewall.[N].status
    string    取值范围：ACTIVE, INACTIVE, ERROR,  PENDING_UPDATE, or PENDING_DELETE,PENDING_CREATE功能说明：防火墙状态
  firewall.[N].tenant_id
    string    功能说明：项目ID约束：只有管理员用户才允许指定非本租户的tenant_id
  firewall.[N].subnets.[N].name
    string    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）功能说明：子网名称
  firewall.[N].subnets.[N].cidr
    string    取值范围：必须在vpc对应cidr范围内功能说明：子网的网段约束：必须是cidr格式
  firewall.[N].subnets.[N].gateway_ip
    string    取值范围：子网网段中的IP地址功能说明：子网的网关约束：必须是ip格式
  firewall.[N].subnets.[N].dhcp_enable
    boolean    取值范围：true（开启），false（关闭）功能说明：子网是否开启dhcp功能约束：不填时默认为true
  firewall.[N].subnets.[N].primary_dns
    string    功能说明：子网dns服务器地址1约束：ip格式
  firewall.[N].subnets.[N].secondary_dns
    string    功能说明：子网dns服务器地址2约束：ip格式
  firewall.[N].subnets.[N].availability_zone
    string    功能说明：子网所在的可用分区标识约束：系统存在的可用分区标识
  firewall.[N].subnets.[N].vpc_id
    string    功能说明：子网所在VPC标识
  firewall.[N].subnets.[N].status
    string    取值范围：ACTIVE,DOWN,UNKNOWN,ERROR功能说明：子网的状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewalls": [
    {
      "admin_state_up": true,
      "description": "",
      "egress_firewall_policy": {
        "id": "6acdd056-356c-4f23-8789-6f0903d14a2e"
      },
      "id": "2daad248-4ff8-4d19-9cdd-35c6de524374",
      "ingress_firewall_policy": {
        "id": "19e603ae-65a3-4fea-b48c-1fc5931d0a8c"
      },
      "name": "jp-fw-test",
      "status": "INACTIVE",
      "subnets": [],
      "tenant_id": "26ae5181a416420998eb2093aaed84d9"
    },
    {
      "admin_state_up": true,
      "description": "",
      "egress_firewall_policy": {
        "id": "04d3a78e-349c-40b4-bbfa-9f0f002646ad"
      },
      "id": "f33cbc5d-8512-4779-af4d-bffad8a0a052",
      "ingress_firewall_policy": {
        "id": "820477df-6033-4026-b3d2-d9271d66d36a"
      },
      "name": "fw-zwx",
      "status": "INACTIVE",
      "subnets": [],
      "tenant_id": "26ae5181a416420998eb2093aaed84d9"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
