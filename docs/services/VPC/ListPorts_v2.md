# ListPorts

查询提交请求的租户的所有端口，单次查询最多返回2000条数据。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    按照admin_state_up进行过滤
  --device_id
    optional    string    query    按照device_id过滤查询
  --device_owner
    optional    string    query    按照device_owner过滤查询
  --enable_efi
    optional    boolean    query    按照是否使能efi过滤查询
  --enterprise_project_id
    optional    string    query    功能说明：企业项目ID，用于基于企业项目的权限管理。
    
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    
    若需要查询当前用户所有企业项目绑定的端口，请传参all_granted_eps。
  --fixed_ips
    optional    array<string>    query    按照fixed_ips=ip_address或者fixed_ips=subnet_id过滤查询
  --id
    optional    array<string>    query    按照port_id过滤查询
  --limit
    optional    integer    query    每页返回的个数
  --mac_address
    optional    string    query    按照mac_address过滤查询
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    string    query    功能说明：按照name过滤查询
    
    取值范围：最大长度不超过255
  --network_id
    optional    string    query    按照network_id过滤查询
  --security_groups
    optional    array<string>    query    按照安全组ID列表过滤查询
  --status
    optional    string    query    功能说明：按照status过滤查询
    
    取值范围：ACTIVE、BUILD、DOWN
  --zone_id
    optional    string    query    功能说明：端口所属可用区
```

## 请求示例

1. 执行 `hcloud VPC ListPorts/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListPorts/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "device_id": "value",
    "device_owner": "value",
    "enable_efi": true,
    "enterprise_project_id": "value",
    "fixed_ips": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "mac_address": "value",
    "marker": "value",
    "name": "value",
    "network_id": "value",
    "security_groups": [
      "value1"
    ],
    "status": "value",
    "zone_id": "value"
  }
}
```

```bash
hcloud VPC ListPorts/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ports.[N].id
    string    端口ID
  ports.[N].name
    string    功能说明：端口名称
    取值范围：0~255个字符，支持中文、英文、字母、_(下划线)、-（中划线）
  ports.[N].network_id
    string    端口所属网络的ID
  ports.[N].admin_state_up
    boolean    功能说明：管理状态
    约束：只支持true，默认为true
  ports.[N].mac_address
    string    功能描述：端口MAC地址
    约束：由系统分配，不支持指定
  ports.[N].fixed_ips.[N].ip_address
    string    功能说明：端口IP地址,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  ports.[N].fixed_ips.[N].subnet_id
    string    功能说明：端口所属子网ID,如果同时指定子网ID和IP地址，会尝试将该子网上的IP地址分配给该端口。
    如果仅指定子网ID，会将该子网中的可用IP分配给该端口。
    如果仅指定IP地址，会尝试分配IP地址（如果该地址是指定网络上任何子网的有效IP）
  ports.[N].device_id
    string    功能说明：端口所属设备ID
    约束：不支持设置和更新，由系统自动维护
  ports.[N].device_owner
    string    功能说明：设备所属
    取值范围：合法设备所属，如network:dhcp、neutron:VIP_PORT、network:router_interface_distributed、network:router_centralized_snat
    约束：不支持设置和更新，由系统自动维护
  ports.[N].tenant_id
    string    项目ID
  ports.[N].status
    string    功能说明：端口状态，Hana硬直通虚拟机端口状态总为DOWN
    取值范围：ACTIVE、BUILD、DOWN
  ports.[N].security_groups.[N]
    array<string>    安全组的ID列表
  ports.[N].allowed_address_pairs.[N].ip_address
    string    功能说明：IP地址
    取值范围：可以是IP地址或CIDR
    约束：不支持0.0.0.0/0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
    如果填写allowed_address_pairs参数，则ip_address是必选参数。
  ports.[N].allowed_address_pairs.[N].mac_address
    string    mac地址
  ports.[N].extra_dhcp_opts.[N].opt_name
    string    Option名称
  ports.[N].extra_dhcp_opts.[N].opt_value
    string    Option值
  ports.[N].binding:vnic_type
    string    功能说明：绑定的vNIC类型
    取值范围：
     - normal（软交换）
     - direct: SRIOV硬直通（不支持）
  ports.[N].dns_assignment.[N].hostname
    string    端口hostname
  ports.[N].dns_assignment.[N].ip_address
    string    端口IP地址
  ports.[N].dns_assignment.[N].fqdn
    string    端口内网fqdn
  ports.[N].dns_name
    string    功能说明：主网卡默认内网DNS名称
    约束：不支持设置和更新，由系统自动维护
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
  ports.[N].binding:profile
    object    功能说明：提供用户设置自定义信息(扩展属性)
  ports.[N].instance_id
    string    功能说明：端口所属实例ID，例如RDS实例ID
    约束：不支持设置和更新，由系统自动维护
  ports.[N].instance_type
    string    功能说明：端口所属实例类型，例如“RDS”
    约束：不支持设置和更新，由系统自动维护
  ports.[N].port_security_enabled
    boolean    功能说明：端口安全使能标记，如果不使能则安全组和dhcp防欺骗不生效
    取值范围：启用（true）或禁用（false）
  ports.[N].zone_id
    string    功能说明：port所属的可用分区
  ports.[N].enable_efi
    boolean    功能说明：是否使能efi，使能则表示端口支持vRoCE能力，默认为false
  ports.[N].ipv6_bandwidth_id
    string    功能说明：IPv6网卡绑定的共享带宽ID
    约束：只有IPv6网卡绑定了共享带宽，才会显示此参数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ports": [
    {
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
    },
    {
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
          "ip_address": "192.168.10.10",
          "subnet_id": "061d3ca2-bd1f-4bd1-a01d-7a5155328c0e"
        }
      ],
      "id": "28ba8f45-7636-45e4-8c0a-675d7663717c",
      "mac_address": "fa:16:3e:3d:91:cd",
      "name": "test1",
      "network_id": "be2fe79a-3ee2-4d87-bd71-5afa78a5670d",
      "security_groups": [
        "0bfc8687-ca18-4c37-ac84-d2198baba585"
      ],
      "status": "DOWN",
      "tenant_id": "43f2d1cca56a40729dcb17212482f34d"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
