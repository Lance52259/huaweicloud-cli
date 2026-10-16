# CreatePort

创建端口。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --port.network_id
    required    string    body    功能说明：端口所属网络的ID
    约束：必须是存在的网络ID
  --port.admin_state_up
    optional    boolean    body    功能说明：管理状态
    取值范围：只支持true，默认为true
  --port.allowed_address_pairs.[N].ip_address
    optional    string    body    功能说明：IP地址
    取值范围：可以是IP地址或CIDR
    约束：不支持0.0.0.0/0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
    如果填写allowed_address_pairs参数，则ip_address是必选参数。
  --port.allowed_address_pairs.[N].mac_address
    optional    string    body    mac地址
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
    optional    string    body    功能说明：端口名称
    取值范围：0~255个字符，支持中文、英文、字母、_(下划线)、-（中划线），默认为空
  --port.security_groups.[N]
    optional    array<string>    body    功能说明：安全组的ID列表；例如："security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"]
    取值范围：默认值为系统默认安全组
  --port.tenant_id
    optional    string    body    功能说明：端口所属项目ID
```

## 请求示例

1. 执行 `hcloud VPC CreatePort/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreatePort/v2 --skeleton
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
      "security_groups": [
        {}
      ],
      "tenant_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC CreatePort/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  port.id
    string    端口ID
  port.name
    string    功能说明：端口名称
    取值范围：0~255个字符，支持中文、英文、字母、_(下划线)、-（中划线）
  port.network_id
    string    端口所属网络的ID
  port.admin_state_up
    boolean    功能说明：管理状态
    约束：只支持true，默认为true
  port.mac_address
    string    功能描述：端口MAC地址
    约束：由系统分配，不支持指定
  port.fixed_ips.[N].ip_address
    string    功能说明：端口IP地址,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  port.fixed_ips.[N].subnet_id
    string    功能说明：端口所属子网ID,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  port.device_id
    string    功能说明：端口所属设备ID
    约束：不支持设置和更新，由系统自动维护
  port.device_owner
    string    功能说明：设备所属
    取值范围：合法设备所属，如network:dhcp、neutron:VIP_PORT、network:router_interface_distributed、network:router_centralized_snat
    约束：不支持设置和更新，由系统自动维护
  port.tenant_id
    string    项目ID
  port.status
    string    功能说明：端口状态，Hana硬直通虚拟机端口状态总为DOWN
    取值范围：ACTIVE、BUILD、DOWN
  port.security_groups.[N]
    array<string>    安全组的ID列表
  port.allowed_address_pairs.[N].ip_address
    string    功能说明：IP地址
    取值范围：可以是IP地址或CIDR
    约束：不支持0.0.0.0/0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
    如果填写allowed_address_pairs参数，则ip_address是必选参数。
  port.allowed_address_pairs.[N].mac_address
    string    mac地址
  port.extra_dhcp_opts.[N].opt_name
    string    Option名称
  port.extra_dhcp_opts.[N].opt_value
    string    Option值
  port.binding:vnic_type
    string    功能说明：绑定的vNIC类型
    取值范围：
     - normal（软交换）
     - direct: SRIOV硬直通（不支持）
  port.dns_assignment.[N].hostname
    string    端口hostname
  port.dns_assignment.[N].ip_address
    string    端口IP地址
  port.dns_assignment.[N].fqdn
    string    端口内网fqdn
  port.dns_name
    string    功能说明：主网卡默认内网DNS名称
    约束：不支持设置和更新，由系统自动维护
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
  port.binding:profile
    object    功能说明：提供用户设置自定义信息(扩展属性)
  port.instance_id
    string    功能说明：端口所属实例ID，例如RDS实例ID
    约束：不支持设置和更新，由系统自动维护
  port.instance_type
    string    功能说明：端口所属实例类型，例如“RDS”
    约束：不支持设置和更新，由系统自动维护
  port.port_security_enabled
    boolean    功能说明：端口安全使能标记，如果不使能则安全组和dhcp防欺骗不生效
    取值范围：启用（true）或禁用（false）
  port.zone_id
    string    功能说明：port所属的可用分区
  port.enable_efi
    boolean    功能说明：是否使能efi，使能则表示端口支持vRoCE能力，默认为false
  port.ipv6_bandwidth_id
    string    功能说明：IPv6网卡绑定的共享带宽ID
    约束：只有IPv6网卡绑定了共享带宽，才会显示此参数
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "port": {
    "admin_state_up": "true",
    "allowed_address_pairs": [],
    "binding:vnic_type": "normal",
    "device_id": "",
    "device_owner": "",
    "dns_name": "",
    "enable_efi": "false",
    "extra_dhcp_opts": [],
    "fixed_ips": [
      {
        "ip_address": "10.128.1.10",
        "subnet_id": "70f2e74b-e660-410a-b754-0ca46744348a"
      }
    ],
    "id": "d00f9c13-412f-4855-8af3-de5d8c24cd60",
    "mac_address": "fa:16:3e:d7:f2:6c",
    "name": "test",
    "network_id": "5b808927-13c9-4e60-a4f4-ed6ffe225167",
    "security_groups": [
      "02b4e8ee-74fa-4a31-802e-5490df11245e"
    ],
    "status": "DOWN",
    "tenant_id": "43f2d1cca56a40729dcb17212482f34d"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
