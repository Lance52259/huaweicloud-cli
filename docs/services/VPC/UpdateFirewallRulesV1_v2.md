# UpdateFirewallRulesV1

更新防火墙规则

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/firewalls/{{firewall_id}}/update_firewall_rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --firewall_id
    required    string    path    防火墙ID
  --firewall.egress_firewall_policy.firewall_rules.[N].action
    optional    string    body    功能说明：策略是否允许
    取值范围：allow,deny，reject
    约束：默认为deny
  --firewall.egress_firewall_policy.firewall_rules.[N].description
    optional    string    body    功能说明：防火墙规则描述
    取值范围：0-255个字符,不支持<>
  --firewall.egress_firewall_policy.firewall_rules.[N].destination_address_group_id
    optional    string    body    功能说明：目的地址组ID
    取值范围：可用的地址组资源的ID
    约束：与destination_ip_address属性互斥，使用destination_address_group_id会覆盖原有destination_ip_address值
  --firewall.egress_firewall_policy.firewall_rules.[N].destination_ip_address
    optional    string    body    功能说明：目的地IP地址，IPV4或IPV6或CIDR
    约束：与destination_address_group_id属性互斥
  --firewall.egress_firewall_policy.firewall_rules.[N].destination_multiport
    optional    string    body    功能说明：目的端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与destination_port属性互斥，使用destination_multiport会将destination_port原有值覆盖
  --firewall.egress_firewall_policy.firewall_rules.[N].destination_port
    optional    string    body    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：目的地端口范围
    约束：与destination_multiport属性互斥
  --firewall.egress_firewall_policy.firewall_rules.[N].enabled
    optional    boolean    body    功能说明：防火墙使能开关
    取值范围：true：开启，false：关闭
    约束：默认true
  --firewall.egress_firewall_policy.firewall_rules.[N].id
    optional    string    body    功能说明：防火墙规则ID
    约束：operate_type取值为delete或modify时，该属性必填
  --firewall.egress_firewall_policy.firewall_rules.[N].ip_version
    optional    integer    body    取值范围：4、6功能说明：IP协议版本约束：默认4
  --firewall.egress_firewall_policy.firewall_rules.[N].name
    optional    string    body    功能说明：防火墙规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、（中划线）、.（点）
  --firewall.egress_firewall_policy.firewall_rules.[N].operate_type
    optional    string    body    功能说明：操作模式
    取值范围：add：添加/插入规则 delete：删除规则 modify：修改规则
  --firewall.egress_firewall_policy.firewall_rules.[N].protocol
    optional    string    body    功能说明：IP协议
    取值范围：icmp,tcp,udp,icmpv6,null
  --firewall.egress_firewall_policy.firewall_rules.[N].source_address_group_id
    optional    string    body    功能说明：源地址组ID
    取值范围：可用的地址组资源的ID
    约束：与source_ip_address属性互斥，使用source_address_group_id会覆盖原有source_ip_address值
  --firewall.egress_firewall_policy.firewall_rules.[N].source_ip_address
    optional    string    body    功能说明：源IP地址，IPV4或IPV6或CIDR
    约束：与source_address_group_id属性互斥
  --firewall.egress_firewall_policy.firewall_rules.[N].source_multiport
    optional    string    body    功能说明：源端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与source_port属性互斥，使用source_multiport会将source_port原有值覆盖
  --firewall.egress_firewall_policy.firewall_rules.[N].source_port
    optional    string    body    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：源端口范围
    约束：与source_multiport属性互斥
  --firewall.egress_firewall_policy.id
    optional    string    body    防火墙策略唯一标识。
  --firewall.egress_firewall_policy.insert_after
    optional    string    body    防火墙规则ID，向该防火墙规则后插入规则。
  --firewall.egress_firewall_policy.insert_before
    optional    string    body    防火墙规则ID，向该防火墙规则前插入规则
  --firewall.ingress_firewall_policy.firewall_rules.[N].action
    optional    string    body    功能说明：策略是否允许
    取值范围：allow,deny，reject
    约束：默认为deny
  --firewall.ingress_firewall_policy.firewall_rules.[N].description
    optional    string    body    功能说明：防火墙规则描述
    取值范围：0-255个字符,不支持<>
  --firewall.ingress_firewall_policy.firewall_rules.[N].destination_address_group_id
    optional    string    body    功能说明：目的地址组ID
    取值范围：可用的地址组资源的ID
    约束：与destination_ip_address属性互斥，使用destination_address_group_id会覆盖原有destination_ip_address值
  --firewall.ingress_firewall_policy.firewall_rules.[N].destination_ip_address
    optional    string    body    功能说明：目的地IP地址，IPV4或IPV6或CIDR
    约束：与destination_address_group_id属性互斥
  --firewall.ingress_firewall_policy.firewall_rules.[N].destination_multiport
    optional    string    body    功能说明：目的端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与destination_port属性互斥，使用destination_multiport会将destination_port原有值覆盖
  --firewall.ingress_firewall_policy.firewall_rules.[N].destination_port
    optional    string    body    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：目的地端口范围
    约束：与destination_multiport属性互斥
  --firewall.ingress_firewall_policy.firewall_rules.[N].enabled
    optional    boolean    body    功能说明：防火墙使能开关
    取值范围：true：开启，false：关闭
    约束：默认true
  --firewall.ingress_firewall_policy.firewall_rules.[N].id
    optional    string    body    功能说明：防火墙规则ID
    约束：operate_type取值为delete或modify时，该属性必填
  --firewall.ingress_firewall_policy.firewall_rules.[N].ip_version
    optional    integer    body    取值范围：4、6功能说明：IP协议版本约束：默认4
  --firewall.ingress_firewall_policy.firewall_rules.[N].name
    optional    string    body    功能说明：防火墙规则名称
    取值范围：0-64个字符，支持数字、字母、中文、_(下划线)、（中划线）、.（点）
  --firewall.ingress_firewall_policy.firewall_rules.[N].operate_type
    optional    string    body    功能说明：操作模式
    取值范围：add：添加/插入规则 delete：删除规则 modify：修改规则
  --firewall.ingress_firewall_policy.firewall_rules.[N].protocol
    optional    string    body    功能说明：IP协议
    取值范围：icmp,tcp,udp,icmpv6,null
  --firewall.ingress_firewall_policy.firewall_rules.[N].source_address_group_id
    optional    string    body    功能说明：源地址组ID
    取值范围：可用的地址组资源的ID
    约束：与source_ip_address属性互斥，使用source_address_group_id会覆盖原有source_ip_address值
  --firewall.ingress_firewall_policy.firewall_rules.[N].source_ip_address
    optional    string    body    功能说明：源IP地址，IPV4或IPV6或CIDR
    约束：与source_address_group_id属性互斥
  --firewall.ingress_firewall_policy.firewall_rules.[N].source_multiport
    optional    string    body    功能说明：源端口范围
    取值范围：支持单端口，连续端口(1-10)以及不连续端口(1,3,5)
    约束：与source_port属性互斥，使用source_multiport会将source_port原有值覆盖
  --firewall.ingress_firewall_policy.firewall_rules.[N].source_port
    optional    string    body    取值范围：整数，比如80，或者以:隔开的范围，比如80:90功能说明：源端口范围
    约束：与source_multiport属性互斥
  --firewall.ingress_firewall_policy.id
    optional    string    body    防火墙策略唯一标识。
  --firewall.ingress_firewall_policy.insert_after
    optional    string    body    防火墙规则ID，向该防火墙规则后插入规则。
  --firewall.ingress_firewall_policy.insert_before
    optional    string    body    防火墙规则ID，向该防火墙规则前插入规则
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC UpdateFirewallRulesV1/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC UpdateFirewallRulesV1/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "firewall": {
      "egress_firewall_policy": {
        "firewall_rules": [
          {
            "action": "string",
            "description": "string",
            "destination_address_group_id": "string",
            "destination_ip_address": "string",
            "destination_multiport": "string",
            "destination_port": "string",
            "enabled": true,
            "id": "string",
            "ip_version": 0,
            "name": "string",
            "operate_type": "add",
            "protocol": "string",
            "source_address_group_id": "string",
            "source_ip_address": "string",
            "source_multiport": "string",
            "source_port": "string"
          }
        ],
        "id": "string",
        "insert_after": "string",
        "insert_before": "string"
      },
      "ingress_firewall_policy": {
        "firewall_rules": [
          {
            "action": "string",
            "description": "string",
            "destination_address_group_id": "string",
            "destination_ip_address": "string",
            "destination_multiport": "string",
            "destination_port": "string",
            "enabled": true,
            "id": "string",
            "ip_version": 0,
            "name": "string",
            "operate_type": "add",
            "protocol": "string",
            "source_address_group_id": "string",
            "source_ip_address": "string",
            "source_multiport": "string",
            "source_port": "string"
          }
        ],
        "id": "string",
        "insert_after": "string",
        "insert_before": "string"
      }
    }
  },
  "path": {
    "firewall_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC UpdateFirewallRulesV1/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
    "id": "04934c10-4f16-48b8-a6a7-eab6dcd5a435",
    "ingress_firewall_policy": {
      "firewall_rules": [
        {
          "action": "allow",
          "description": "",
          "destination_ip_address": "0.0.0.0/0",
          "enabled": true,
          "id": "ebc15f8c-2370-405a-b511-f9dd700eba1c",
          "ip_version": 4,
          "name": "",
          "operate_type": "normal",
          "protocol": "tcp",
          "source_ip_address": "0.0.0.0/23",
          "source_port": "35",
          "tenant_id": "d72f8de936da4ff289a8edb980420155"
        }
      ],
      "id": "d6e49224-5874-4b5f-8a3d-4efa443a972c"
    },
    "status": "INACTIVE"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
