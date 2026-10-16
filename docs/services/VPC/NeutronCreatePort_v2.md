# NeutronCreatePort

创建端口。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v2.0/ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --port.network_id
    required    string    body    端口所属网络ID
  --port.admin_state_up
    optional    boolean    body    功能说明：管理状态
    约束：只支持true
  --port.allowed_address_pairs.[N].ip_address
    optional    string    body    功能说明：IP地址
    取值范围：可以是IP地址或CIDR
    约束：不支持0.0.0.0/0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
    如果填写allowed_address_pairs参数，则ip_address是必选参数。
  --port.allowed_address_pairs.[N].mac_address
    optional    string    body    mac地址
  --port.binding:profile.{*}
    optional    object    body    扩展属性：提供用户设置自定义信息
    【使用说明】
    	internal_elb字段，布尔类型，普通租户可见。只有在创建内网ELB的虚拟IP的网卡时设置为true。普通租户没有权限更改该字段，由系统维护。
    举例：{"internal_elb": true}
    	disable_security_groups字段，布尔类型，普通租户可见。默认为false高性能通信场景下，允许指定为true普通租户可见。仅支持创建port和读取时指定。当前仅支持指定为true，不支持指定为false
    举例：{"disable_security_groups"：true }，
    当前仅支持指定为true，不支持指定为false，指定为true时，FWaaS功能不生效。
    	仅对于“华北-北京二”：udp_srvports和tcp_srvports，字段，字符串类型，默认不设置udp_srvports和tcp_srvports字段。允许指定udp_srvports和tcp_srvports字段为端口号，表示这些端口的tcp报文和udp报文可支持高并发连接，但是此类报文不受ACL和安全组规则的限制。udp_srvports和tcp_srvports字段同时支持更新操作。
    −	格式：
    {"tcp_srvports": "port1 port2 port3", "udp_srvports": "port1 port2 port3"}
    端口号之间以空格间隔，最多允许指定的端口号总共为15个，端口号范围是1到65535。
    −	示例：{"tcp_srvports": "80 443", "udp_srvports": "53"}
    示例表示入方向目的端口为80或者443的tcp报文可支持高并发连接。入方向目的端口为53的udp报文可支持高并发连接。但是此类报文不受ACL和安全组规则的限制。
  --port.binding:vnic_type
    optional    string    body    绑定的vNIC类型
     - normal: 软交换
  --port.device_owner
    optional    string    body    功能说明：端口设备所属
    取值范围：目前只支持指定""和"neutron:VIP_PORT"；neutron:VIP_PORT表示创建的是VIP
  --port.extra_dhcp_opts.[N].opt_name
    optional    string    body    Option名称
  --port.extra_dhcp_opts.[N].opt_value
    optional    string    body    Option值
  --port.fixed_ips.[N].ip_address
    optional    string    body    功能说明：端口IP地址,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  --port.fixed_ips.[N].subnet_id
    optional    string    body    功能说明：端口所属子网ID,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  --port.name
    optional    string    body    功能说明：端口的名称
    取值范围：0-255个字符
  --port.port_security_enabled
    optional    boolean    body    功能说明：端口安全使能标记，如果不使能则安全组和dhcp防欺骗不生效
    取值范围：启用（true）或禁用（false）
  --port.security_groups.[N]
    optional    array<string>    body    功能说明：作用在该端口上的安全组的ID列表
    约束：不支持更新为空
```

## 请求示例

1. 执行 `hcloud VPC NeutronCreatePort/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronCreatePort/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "port": {
      "admin_state_up": true,
      "allowed_address_pairs": [
        {
          "ip_address": "value",
          "mac_address": "value"
        }
      ],
      "binding:profile": {
        "{*}": "value"
      },
      "binding:vnic_type": "value",
      "device_owner": "value",
      "extra_dhcp_opts": [
        {
          "opt_name": "value",
          "opt_value": "value"
        }
      ],
      "fixed_ips": [
        {
          "ip_address": "value",
          "subnet_id": "value"
        }
      ],
      "name": "value",
      "network_id": "value",
      "port_security_enabled": true,
      "security_groups": [
        {}
      ]
    }
  }
}
```

```bash
hcloud VPC NeutronCreatePort/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  port.admin_state_up
    boolean    功能说明：端口管理状态
    约束：目前支持true
  port.allowed_address_pairs.[N].ip_address
    string    功能说明：IP地址
    取值范围：可以是IP地址或CIDR
    约束：不支持0.0.0.0/0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
    如果填写allowed_address_pairs参数，则ip_address是必选参数。
  port.allowed_address_pairs.[N].mac_address
    string    mac地址
  port.binding:profile
    object    扩展属性：提供用户设置自定义信息
    【使用说明】
    	internal_elb字段，布尔类型，普通租户可见。只有在创建内网ELB的虚拟IP的网卡时设置为true。普通租户没有权限更改该字段，由系统维护。
    举例：{"internal_elb": true}
    	disable_security_groups字段，布尔类型，普通租户可见。默认为false高性能通信场景下，允许指定为true普通租户可见。仅支持创建port和读取时指定。当前仅支持指定为true，不支持指定为false
    举例：{"disable_security_groups"：true }，
    当前仅支持指定为true，不支持指定为false，指定为true时，FWaaS功能不生效。
    	仅对于“华北-北京二”：udp_srvports和tcp_srvports，字段，字符串类型，默认不设置udp_srvports和tcp_srvports字段。允许指定udp_srvports和tcp_srvports字段为端口号，表示这些端口的tcp报文和udp报文可支持高并发连接，但是此类报文不受ACL和安全组规则的限制。udp_srvports和tcp_srvports字段同时支持更新操作。
    −	格式：
    {"tcp_srvports": "port1 port2 port3", "udp_srvports": "port1 port2 port3"}
    端口号之间以空格间隔，最多允许指定的端口号总共为15个，端口号范围是1到65535。
    −	示例：{"tcp_srvports": "80 443", "udp_srvports": "53"}
    示例表示入方向目的端口为80或者443的tcp报文可支持高并发连接。入方向目的端口为53的udp报文可支持高并发连接。但是此类报文不受ACL和安全组规则的限制。
  port.binding:vif_details.primary_interface
    boolean    是否为虚拟机的主网卡。
  port.binding:vif_details.port_filter
    boolean    是否提供端口过滤特性, 如安全组和反MAC/IP欺骗。
  port.binding:vif_details.ovs_hybrid_plug
    boolean    是否为ovs/bridge混合模式。
  port.binding:vif_details.vlan_id
    integer    辅助弹性网卡的vlan ID。
  port.binding:vif_details.parent_id
    string    辅助弹性网卡的宿主网卡ID。
  port.binding:vif_details.parent_device_id
    string    辅助弹性网卡的宿主网卡所属的设备ID。
  port.binding:vnic_type
    string    功能说明：绑定的vNIC类型
     - normal：软交换
  port.device_id
    string    功能说明：端口设备ID
    约束：不支持设置和更新，由系统自动维护，该字段非空的端口不允许删除。
  port.device_owner
    string    功能说明：端口设备所属（DHCP/Router/ Nova等）
    约束：不支持更新，只允许用户在创建虚拟IP端口时，为虚拟IP端口设置device_owner为neutron:VIP_PORT，当端口的该字段不为空时，仅支持该字段为neutron:VIP_PORT时的端口删除。该字段非空的端口不允许删除。
  port.dns_assignment.[N].hostname
    string    端口hostname
  port.dns_assignment.[N].ip_address
    string    端口IP地址
  port.dns_assignment.[N].fqdn
    string    端口内网fqdn
  port.dns_name
    string    功能说明：扩展属性：主网卡默认内网DNS名称
    约束：不支持设置和更新，由系统自动维护,访问该默认内网域名前，请确保子网使用当前系统提供的DNS
  port.extra_dhcp_opts.[N].opt_name
    string    Option名称
  port.extra_dhcp_opts.[N].opt_value
    string    Option值
  port.fixed_ips.[N].ip_address
    string    功能说明：端口IP地址,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  port.fixed_ips.[N].subnet_id
    string    功能说明：端口所属子网ID,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  port.id
    string    端口ID
  port.mac_address
    string    功能说明：端口mac地址
    约束：只支持系统动态分配，不支持指定
  port.name
    string    功能说明：端口的名称
    取值范围：0-255个字符
  port.network_id
    string    端口所属网络ID
  port.port_security_enabled
    boolean    功能说明：端口安全使能标记，如果不使能则安全组和dhcp防欺骗不生效
    取值范围：启用（true）或禁用（false）
  port.security_groups.[N]
    array<string>    功能说明：作用在该端口上的安全组的ID列表
    约束：不支持更新为空
  port.status
    string    功能说明：端口状态
    取值范围：ACTIVE，BUILD，DOWN
    约束：Hana硬直通虚拟机端口状态总为DOWN
  port.tenant_id
    string    项目ID
  port.project_id
    string    项目ID
  port.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  port.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "port": {
    "admin_state_up": true,
    "allowed_address_pairs": [],
    "binding:profile": {},
    "binding:vif_details": {},
    "binding:vnic_type": "normal",
    "created_at": "2018-09-20T01:45:26",
    "device_id": "",
    "device_owner": "",
    "extra_dhcp_opts": [],
    "fixed_ips": [],
    "id": "a7d98f3c-b42f-460b-96a1-07601e145961",
    "mac_address": "fa:16:3e:01:f7:90",
    "name": "port-test",
    "network_id": "00ae08c5-f727-49ab-ad4b-b069398aa171",
    "port_security_enabled": true,
    "project_id": "db82c9e1415a464ea68048baa8acc6b8",
    "security_groups": [
      "d0d58aa9-cda9-414c-9c52-6c3daf8534e6"
    ],
    "status": "DOWN",
    "tenant_id": "db82c9e1415a464ea68048baa8acc6b8",
    "updated_at": "2018-09-20T01:45:26"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
