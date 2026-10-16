# UpdateFirewall

更新防火墙。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/firewalls/{{firewall_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --firewall_id
    required    string    path    防火墙ID
  --firewall.name
    required    string    body    1、取值范围：0-255个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）2、功能说明：防火墙名称
  --firewall.admin_state_up
    optional    boolean    body    功能说明：防火墙的使能开关取值范围：true（开启）、false（关闭）约束：默认为true
  --firewall.description
    optional    string    body    1、取值范围：0-1024个字符2、功能说明：防火墙描述
  --firewall.subnets.id
    optional    string    body    子网唯一标识
  --firewall.subnets.vpc_id
    optional    string    body    子网所在VPC标识
```

## 请求示例

1. 执行 `hcloud VPC UpdateFirewall/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC UpdateFirewall/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "firewall": {
      "admin_state_up": true,
      "description": "value",
      "name": "value",
      "subnets": {
        "id": "value",
        "vpc_id": "value"
      }
    }
  },
  "path": {
    "firewall_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud VPC UpdateFirewall/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  firewall.admin_state_up
    boolean    取值范围：true（开启），false（关闭）功能说明：防火墙的使能开关约束：默认为true
  firewall.description
    string    取值范围：0-1024个字符功能说明：防火墙描述
  firewall.egress_firewall_policy.[N].name
    string    防火墙策略名称
  firewall.egress_firewall_policy.[N].firewall_rules.[N].action
    string    功能说明：策略是否允许
    取值范围：allow,deny，reject
    约束：默认为deny
  firewall.egress_firewall_policy.[N].firewall_rules.[N].description
    string    功能说明：防火墙规则描述
    取值范围：0-255个字符,不支持<>
  firewall.egress_firewall_policy.[N].firewall_rules.[N].destination_ip_address
    string    功能说明：目的地IP地址，IPV4或IPV6或CIDR
    约束：与destination_address_group_id属性互斥
  firewall.egress_firewall_policy.[N].firewall_rules.[N].destination_port
    string    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：目的地端口范围
    约束：与destination_multiport属性互斥
  firewall.egress_firewall_policy.[N].firewall_rules.[N].enabled
    boolean    功能说明：防火墙使能开关
    取值范围：true：开启，false：关闭
    约束：默认true
  firewall.egress_firewall_policy.[N].firewall_rules.[N].id
    string    功能说明：防火墙规则ID
    约束：operate_type取值为delete或modify时，该属性必填
  firewall.egress_firewall_policy.[N].firewall_rules.[N].name
    string    功能说明：防火墙规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、（中划线）、.（点）
  firewall.egress_firewall_policy.[N].firewall_rules.[N].protocol
    string    功能说明：IP协议
    取值范围：icmp,tcp,udp,icmpv6,null
  firewall.egress_firewall_policy.[N].firewall_rules.[N].source_ip_address
    string    功能说明：源IP地址，IPV4或IPV6或CIDR
    约束：与source_address_group_id属性互斥
  firewall.egress_firewall_policy.[N].firewall_rules.[N].source_port
    string    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：源端口范围
    约束：与source_multiport属性互斥
  firewall.egress_firewall_policy.[N].firewall_rules.[N].ip_version
    integer    取值范围：4、6功能说明：IP协议版本约束：默认4
  firewall.egress_firewall_policy.[N].firewall_rules.[N].operate_type
    string    功能说明：操作模式
    取值范围：add：添加/插入规则 delete：删除规则 modify：修改规则
  firewall.egress_firewall_policy.[N].firewall_rules.[N].source_multiport
    string    功能说明：源端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与source_port属性互斥，使用source_multiport会将source_port原有值覆盖
  firewall.egress_firewall_policy.[N].firewall_rules.[N].destination_multiport
    string    功能说明：目的端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与destination_port属性互斥，使用destination_multiport会将destination_port原有值覆盖
  firewall.egress_firewall_policy.[N].firewall_rules.[N].source_address_group_id
    string    功能说明：源地址组ID
    取值范围：可用的地址组资源的ID
    约束：与source_ip_address属性互斥，使用source_address_group_id会覆盖原有source_ip_address值
  firewall.egress_firewall_policy.[N].firewall_rules.[N].destination_address_group_id
    string    功能说明：目的地址组ID
    取值范围：可用的地址组资源的ID
    约束：与destination_ip_address属性互斥，使用destination_address_group_id会覆盖原有destination_ip_address值
  firewall.egress_firewall_policy.[N].tenant_id
    string    项目ID.
  firewall.egress_firewall_policy.[N].description
    string    防火墙策略描述信息.
  firewall.egress_firewall_policy.[N].shared
    boolean    仅限管理员，指示此网络是否在所有项目之间共享
  firewall.egress_firewall_policy.[N].audited
    boolean    每次更改防火墙策略或其关联规则时，API都会将此属性设置为false。要审核策略，请将此属性显式设置为true。
  firewall.egress_firewall_policy.[N].id
    string    防火墙策略ID.
  firewall.ingress_firewall_policy.[N].name
    string    防火墙策略名称
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].action
    string    功能说明：策略是否允许
    取值范围：allow,deny，reject
    约束：默认为deny
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].description
    string    功能说明：防火墙规则描述
    取值范围：0-255个字符,不支持<>
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].destination_ip_address
    string    功能说明：目的地IP地址，IPV4或IPV6或CIDR
    约束：与destination_address_group_id属性互斥
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].destination_port
    string    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：目的地端口范围
    约束：与destination_multiport属性互斥
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].enabled
    boolean    功能说明：防火墙使能开关
    取值范围：true：开启，false：关闭
    约束：默认true
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].id
    string    功能说明：防火墙规则ID
    约束：operate_type取值为delete或modify时，该属性必填
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].name
    string    功能说明：防火墙规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、（中划线）、.（点）
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].protocol
    string    功能说明：IP协议
    取值范围：icmp,tcp,udp,icmpv6,null
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].source_ip_address
    string    功能说明：源IP地址，IPV4或IPV6或CIDR
    约束：与source_address_group_id属性互斥
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].source_port
    string    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：源端口范围
    约束：与source_multiport属性互斥
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].ip_version
    integer    取值范围：4、6功能说明：IP协议版本约束：默认4
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].operate_type
    string    功能说明：操作模式
    取值范围：add：添加/插入规则 delete：删除规则 modify：修改规则
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].source_multiport
    string    功能说明：源端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与source_port属性互斥，使用source_multiport会将source_port原有值覆盖
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].destination_multiport
    string    功能说明：目的端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与destination_port属性互斥，使用destination_multiport会将destination_port原有值覆盖
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].source_address_group_id
    string    功能说明：源地址组ID
    取值范围：可用的地址组资源的ID
    约束：与source_ip_address属性互斥，使用source_address_group_id会覆盖原有source_ip_address值
  firewall.ingress_firewall_policy.[N].firewall_rules.[N].destination_address_group_id
    string    功能说明：目的地址组ID
    取值范围：可用的地址组资源的ID
    约束：与destination_ip_address属性互斥，使用destination_address_group_id会覆盖原有destination_ip_address值
  firewall.ingress_firewall_policy.[N].tenant_id
    string    项目ID.
  firewall.ingress_firewall_policy.[N].description
    string    防火墙策略描述信息.
  firewall.ingress_firewall_policy.[N].shared
    boolean    仅限管理员，指示此网络是否在所有项目之间共享
  firewall.ingress_firewall_policy.[N].audited
    boolean    每次更改防火墙策略或其关联规则时，API都会将此属性设置为false。要审核策略，请将此属性显式设置为true。
  firewall.ingress_firewall_policy.[N].id
    string    防火墙策略ID.
  firewall.id
    string    功能说明：uuid形式的一个资源标识
  firewall.name
    string    取值范围：0-255个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）功能说明：防火墙名称
  firewall.status
    string    取值范围：ACTIVE, INACTIVE, ERROR,  PENDING_UPDATE, or PENDING_DELETE,PENDING_CREATE功能说明：防火墙状态
  firewall.tenant_id
    string    功能说明：项目ID约束：只有管理员用户才允许指定非本租户的tenant_id
  firewall.subnets.[N].name
    string    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）功能说明：子网名称
  firewall.subnets.[N].cidr
    string    取值范围：必须在vpc对应cidr范围内功能说明：子网的网段约束：必须是cidr格式
  firewall.subnets.[N].gateway_ip
    string    取值范围：子网网段中的IP地址功能说明：子网的网关约束：必须是ip格式
  firewall.subnets.[N].dhcp_enable
    boolean    取值范围：true（开启），false（关闭）功能说明：子网是否开启dhcp功能约束：不填时默认为true
  firewall.subnets.[N].primary_dns
    string    功能说明：子网dns服务器地址1约束：ip格式
  firewall.subnets.[N].secondary_dns
    string    功能说明：子网dns服务器地址2约束：ip格式
  firewall.subnets.[N].availability_zone
    string    功能说明：子网所在的可用分区标识约束：系统存在的可用分区标识
  firewall.subnets.[N].vpc_id
    string    功能说明：子网所在VPC标识
  firewall.subnets.[N].status
    string    取值范围：ACTIVE,DOWN,UNKNOWN,ERROR功能说明：子网的状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "firewall": {
    "admin_state_up": "true",
    "description": "test fw1",
    "egress_firewall_policy": [
      {
        "audited": "false",
        "description": "",
        "firewall_rules": [
          {
            "action": "allow",
            "destination_ip_address": "4.xx.xx.4/32",
            "destination_port": "30-100",
            "enabled": "true",
            "protocol": "tcp",
            "source_ip_address": " 2.xx.xx.3/32",
            "source_port": "1-100"
          }
        ],
        "id": "c69933c1-b472-44f9-8226-30dc4ffd454c",
        "name": "test-policy",
        "public": "false",
        "tenant_id": "45977fa2dbd7482098dd68d0d8970117"
      }
    ],
    "enabled": "true",
    "id": "3b0ef8f4-82c7-44d4-a4fb-6177f9a21977",
    "ingress_firewall_policy": [],
    "name": "FW1",
    "ports": [
      "650bfd2f-7766-4a0d-839f-218f33e16998"
    ],
    "public": "true",
    "status": "PENDING_CREATE",
    "subnets": [
      {
        "availability_zone": "aa-bb-cc",
        "cidr": "192.168.20.0/24",
        "dhcp_enable": "true",
        "gateway_ip": "192.168.20.1",
        "name": "subnet",
        "primary_dns": "114.xx.xx.114",
        "secondary_dns": "114.xx.xx.115",
        "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
      }
    ],
    "tenant_id": "45977fa2dbd7482098dd68d0d8970117"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
