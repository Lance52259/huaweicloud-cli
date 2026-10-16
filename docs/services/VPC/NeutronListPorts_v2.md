# NeutronListPorts

查询提交请求的租户的所有端口，单次查询最多返回2000条数据，超过2000后会返回分页标记。分页查询请参考分页查询。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --admin_state_up
    optional    boolean    query    按照端口的管理状态过滤查询，取值范围：true or false
  --device_id
    optional    string    query    按照端口的设备ID过滤查询
  --device_owner
    optional    string    query    按照端口的设备所属过滤查询
  --fixed_ips
    optional    array<string>    query    按照端口的IP地址过滤查询，fixed_ips=ip_address或者fixed_ips=subnet_id过滤查询
  --id
    optional    string    query    按照端口的ID过滤查询
  --limit
    optional    integer    query    每页返回的个数
  --mac_address
    optional    string    query    按照端口的mac地址过滤查询
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    string    query    按照端口的名称过滤查询
  --network_id
    optional    string    query    按照端口所属的网络ID过滤查询
  --security_groups
    optional    array<string>    query    按照安全组ID列表过滤查询
  --status
    optional    string    query    按照端口状态过滤查询，取值范围：ACTIVE、BUILD、DOWN
  --tenant_id
    optional    string    query    按照端口所属的项目ID过滤查询
```

## 请求示例

1. 执行 `hcloud VPC NeutronListPorts/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronListPorts/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "admin_state_up": true,
    "device_id": "value",
    "device_owner": "value",
    "fixed_ips": [
      "value1"
    ],
    "id": "value",
    "limit": 1,
    "mac_address": "value",
    "marker": "value",
    "name": "value",
    "network_id": "value",
    "security_groups": [
      "value1"
    ],
    "status": "value",
    "tenant_id": "value"
  }
}
```

```bash
hcloud VPC NeutronListPorts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ports.[N].admin_state_up
    boolean    功能说明：端口管理状态
    约束：目前支持true
  ports.[N].allowed_address_pairs.[N].ip_address
    string    功能说明：IP地址
    取值范围：可以是IP地址或CIDR
    约束：不支持0.0.0.0/0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
    如果填写allowed_address_pairs参数，则ip_address是必选参数。
  ports.[N].allowed_address_pairs.[N].mac_address
    string    mac地址
  ports.[N].binding:profile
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
  ports.[N].binding:vif_details.primary_interface
    boolean    是否为虚拟机的主网卡。
  ports.[N].binding:vif_details.port_filter
    boolean    是否提供端口过滤特性, 如安全组和反MAC/IP欺骗。
  ports.[N].binding:vif_details.ovs_hybrid_plug
    boolean    是否为ovs/bridge混合模式。
  ports.[N].binding:vif_details.vlan_id
    integer    辅助弹性网卡的vlan ID。
  ports.[N].binding:vif_details.parent_id
    string    辅助弹性网卡的宿主网卡ID。
  ports.[N].binding:vif_details.parent_device_id
    string    辅助弹性网卡的宿主网卡所属的设备ID。
  ports.[N].binding:vnic_type
    string    功能说明：绑定的vNIC类型
     - normal：软交换
  ports.[N].device_id
    string    功能说明：端口设备ID
    约束：不支持设置和更新，由系统自动维护，该字段非空的端口不允许删除。
  ports.[N].device_owner
    string    功能说明：端口设备所属（DHCP/Router/ Nova等）
    约束：不支持更新，只允许用户在创建虚拟IP端口时，为虚拟IP端口设置device_owner为neutron:VIP_PORT，当端口的该字段不为空时，仅支持该字段为neutron:VIP_PORT时的端口删除。该字段非空的端口不允许删除。
  ports.[N].dns_assignment.[N].hostname
    string    端口hostname
  ports.[N].dns_assignment.[N].ip_address
    string    端口IP地址
  ports.[N].dns_assignment.[N].fqdn
    string    端口内网fqdn
  ports.[N].dns_name
    string    功能说明：扩展属性：主网卡默认内网DNS名称
    约束：不支持设置和更新，由系统自动维护,访问该默认内网域名前，请确保子网使用当前系统提供的DNS
  ports.[N].extra_dhcp_opts.[N].opt_name
    string    Option名称
  ports.[N].extra_dhcp_opts.[N].opt_value
    string    Option值
  ports.[N].fixed_ips.[N].ip_address
    string    功能说明：端口IP地址,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  ports.[N].fixed_ips.[N].subnet_id
    string    功能说明：端口所属子网ID,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  ports.[N].id
    string    端口ID
  ports.[N].mac_address
    string    功能说明：端口mac地址
    约束：只支持系统动态分配，不支持指定
  ports.[N].name
    string    功能说明：端口的名称
    取值范围：0-255个字符
  ports.[N].network_id
    string    端口所属网络ID
  ports.[N].port_security_enabled
    boolean    功能说明：端口安全使能标记，如果不使能则安全组和dhcp防欺骗不生效
    取值范围：启用（true）或禁用（false）
  ports.[N].security_groups.[N]
    array<string>    功能说明：作用在该端口上的安全组的ID列表
    约束：不支持更新为空
  ports.[N].status
    string    功能说明：端口状态
    取值范围：ACTIVE，BUILD，DOWN
    约束：Hana硬直通虚拟机端口状态总为DOWN
  ports.[N].tenant_id
    string    项目ID
  ports.[N].project_id
    string    项目ID
  ports.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  ports.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  ports_links.[N].href
    string    API链接
  ports_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ports": [
    {
      "admin_state_up": true,
      "allowed_address_pairs": [],
      "binding:vnic_type": "normal",
      "device_id": "e6c05704-c907-4cc1-8106-69b0996c43b9",
      "device_owner": "compute:az3.dc1",
      "dns_assignment": [
        {
          "fqdn": "ip-172-16-0-37.xxx.compute.internal.",
          "hostname": "ip-172-16-0-37",
          "ip_address": "172.16.0.37"
        }
      ],
      "dns_name": "ip-172-16-0-37",
      "extra_dhcp_opts": [],
      "fixed_ips": [
        {
          "ip_address": "172.16.0.37",
          "subnet_id": "b3ac1347-63f2-4e82-b853-3d86416a0db5"
        }
      ],
      "id": "7bb64706-6e46-4f94-a28a-4bc7caaab87d",
      "mac_address": "fa:16:3e:f1:0b:09",
      "name": "port_vm_50_3",
      "network_id": "a54e1b19-ce78-4b7e-b28b-d2d716cdc161",
      "port_security_enabled": true,
      "security_groups": [
        "ef69bc60-2f4b-4f97-b95b-e3b68df0c0b2"
      ],
      "status": "ACTIVE",
      "tenant_id": "6c9298ec8c874f7f99688489ab65f90e"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
