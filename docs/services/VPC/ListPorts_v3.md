# ListPorts

当您的端口创建成功后，您可以通过调用该接口查询所有端口信息，包括端口ID、IP地址、所属云服务实例等。

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ports`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --admin_state_up
    optional    boolean    query    **参数解释**：
    端口的管理状态。
    **取值范围**：
    true，false，默认值true。
  --allowed_address_pairs
    optional    array<string>    query    **参数解释**：
    端口的IP/Mac对列表。
    **取值范围**：
    - allowed_address_pairs=ip_address={ip_address}，其中{ip_address}填IP地址，如192.168.21.22。
    - allowed_address_pairs=mac_address={mac_address}，其中{mac_address}填MAC地址，如fa:16:3e:b1:da:62。
  --binding:host_id
    optional    array<string>    query    **参数解释**：
    端口所在的主机ID。
    **取值范围**：
    不涉及。
  --description
    optional    array<string>    query    **参数解释**：
    端口的描述信息。
    **取值范围**：
    0-255个字符，不能包含“<”和“>”。
  --device_id
    optional    array<string>    query    **参数解释**：
    端口所属的设备ID。
    **取值范围**：
    带“-”的标准UUID格式。
  --device_owner
    optional    array<string>    query    **参数解释**：
    端口所属的设备名称。
    **取值范围**：
    - network:dhcp, 表示DHCP服务
    - network:router_interface_distributed, 表示子网网关地址
    - compute:xxx, 表示云服务器网卡私有IP地址，其中XXX对应具体的可用区名称，例如compute:aa-bb-cc表示私有IP地址被可用区aa-bb-cc内的云服务器使用
    - neutron:VIP_PORT, 表示虚拟IP地址
    - neutron:LOADBALANCERV2, 表示共享型ELB
    - neutron:LOADBALANCERV3, 表示独享型ELB
    - network:endpoint_interface, 表示VPC终端节点
    - network:nat_gateway, 表示NAT网关
    - network:ucmp, 表示UCMP端口，为企业路由器服务所用
  --device_owner_prefixlike
    optional    string    query    **参数解释**：
    端口所属的设备名称前缀。
    **取值范围**：
    - network：过滤出device_owner前缀是network的端口，如DHCP端口。
    - compute：过滤出device_owner前缀是compute的端口，如云服务器网卡。
    - neutron：过滤出device_owner前缀是compute的端口，如虚拟IP地址。
  --enable_elastic
    optional    string    query    查询弹性网络端口（空port和虚拟机port）
  --fixed_ips
    optional    string    query    -
  --id
    optional    array<string>    query    **参数解释**：
    端口的资源ID。
    **取值范围**：
    带“-”的标准UUID格式。
  --instance_id
    optional    string    query    **参数解释**：
    端口所属的云服务实例ID，例如RDS实例ID。
    **取值范围**：
    不涉及。
  --instance_type
    optional    string    query    **参数解释**：
    端口所属的云服务实例类型，例如“RDS”。
    **取值范围**：
    不涉及。
  --limit
    optional    integer    query    **参数解释**：
    每页返回的个数。
    **取值范围**：
    0-2000。
  --mac_address
    optional    array<string>    query    **参数解释**：
    端口的MAC地址。
    **取值范围**：
    不涉及
  --marker
    optional    string    query    **参数解释**：
    分页查询起始的资源ID，为空时查询第一页。
    **取值范围**：
    带“-”的标准UUID格式。
  --name
    optional    array<string>    query    **参数解释**：
    端口的名称。
    **取值范围**：
    默认为空，最大长度不超过255。
  --network_id
    optional    string    query    **参数解释**：
    端口所在的子网ID。
    **取值范围**：
    带“-”的标准UUID格式。
  --private_ips
    optional    array<string>    query    **参数解释**：
    端口的私有IP地址。
    **取值范围**：
    - private_ips=ip_address={ip_address}，其中{ip_address}填IP地址，如192.168.21.22。
    - private_ips=subnet_cidr_id={subnet_id}，其中{subnet_id}填IPv4子网或IPv6子网的ID，如011fc878-5521-4654-a1ad-f5b0b5820302。
  --security_groups
    optional    array<string>    query    **参数解释**：
    端口绑定的安全组列表。
    **取值范围**：
    不涉及。
  --status
    optional    string    query    **参数解释**：
    端口的状态。
    **取值范围**：
    - ACTIVE：端口处- 于活动状态，可以正常进行网络通信。
    - BUILD：端口正在创建或配置中。
    - DOWN：端口处于非活动状态，不能进行网络通信。Hana 硬直通虚拟机端口状态总为DOWN。
  --tags
    optional    string    query    **参数解释**：
    端口的标签信息，包括标签键和标签值，可用来分类和标识资源。详情请参见Tag对象。
    **取值范围**：
    不涉及。
  --virsubnet_id
    optional    array<string>    query    **参数解释**：
    端口所在的虚拟子网ID。
    **取值范围**：
    带“-”的标准UUID格式。
  --vpc_id
    optional    array<string>    query    **参数解释**：
    端口所在的VPC的ID。
    **取值范围**：
    带“-”的标准UUID格式。
```

## 请求示例

1. 执行 `hcloud VPC ListPorts/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListPorts/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "allowed_address_pairs": [
      "value1"
    ],
    "binding:host_id": [
      "value1"
    ],
    "description": [
      "value1"
    ],
    "device_id": [
      "value1"
    ],
    "device_owner": [
      "value1"
    ],
    "device_owner_prefixlike": "value",
    "enable_elastic": "value",
    "fixed_ips": "value",
    "id": [
      "value1"
    ],
    "instance_id": "value",
    "instance_type": "value",
    "limit": 1,
    "mac_address": [
      "value1"
    ],
    "marker": "value",
    "name": [
      "value1"
    ],
    "network_id": "value",
    "private_ips": [
      "value1"
    ],
    "security_groups": [
      "value1"
    ],
    "status": "value",
    "tags": "value",
    "virsubnet_id": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud VPC ListPorts/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ports.[N].admin_state_up
    boolean    **参数解释**：
    端口的管理状态。
    **取值范围**：
    true，false，默认值true。
  ports.[N].binding:host_id
    string    **参数解释**：
    端口所在的主机ID。
    **取值范围**：
    不涉及。
  ports.[N].binding:profile
    object    **参数解释**：
    端口的用户自定义信息。
    **取值范围**：
    不涉及。
  ports.[N].binding:vif_details.primary_interface
    boolean    **参数解释**：
    表示该网卡是否为云服务器的主网卡。
    **取值范围**：
    - true：该网卡是云服务器的主网卡。
    - false：该网卡不是云服务器的主网卡。
  ports.[N].binding:vif_details.port_filter
    boolean    **参数解释**：
    表示该网络服务提供端口过滤特性，如安全组和反MAC/IP欺骗。
    **取值范围**：
    - true：提供端口过滤特性。
    - false：未提供端口过滤特性。
  ports.[N].binding:vif_details.ovs_hybrid_plug
    boolean    **参数解释**：
    是否为ovs/bridge混合模式。
    **取值范围**：
    - true：ovs/bridge混合模式。
    - false：非ovs/bridge混合模式。
  ports.[N].binding:vif_details.vlan_id
    integer    **参数解释**：
    辅助弹性网卡的vlan ID。
    **取值范围**：
    不涉及。
  ports.[N].binding:vif_details.parent_id
    string    **参数解释**：
    辅助弹性网卡的宿主网卡ID。
    **取值范围**：
    不涉及。
  ports.[N].binding:vif_details.parent_device_id
    string    **参数解释**：
    辅助弹性网卡的宿主网卡所属的设备ID。
    **取值范围**：
    不涉及。
  ports.[N].binding:vif_type
    string    **参数解释**：
    端口绑定的虚拟接口类型 (ovs/hw_veb等)，扩展属性。
    **取值范围**：
    - ovs：表示使用 Open vSwitch（OVS）作为虚拟交换机
    - bridge：表示使用 Linux 内核桥接（bridge）实现虚拟网络
    - hw_veb：表示硬件虚拟以太网桥（Hardware Virtual Ethernet Bridge），通常用于支持 SR-IOV 的硬件网卡
    - vhostuser：表示使用 vhost-user 协议（基于 Unix 域套接字）与外部虚拟交换机通信
    - distributed：表示用于分布式虚拟交换机
    - binding_failed：表示端口绑定失败
    - unbound：表示该端口未绑定到任何网络后端
  ports.[N].binding:vnic_type
    string    **参数解释**：
    绑定的vNIC类型。
    **取值范围**：
    - normal: 软交换。
    - direct: SRIOV硬直通（不支持）。
    - baremetal：用于裸金属服务器。
  ports.[N].created_at
    string    **参数解释**：
    端口的创建时间。
    **取值范围**：
    UTC时间，格式: yyyy-MM-ddTHH:mm:ss。
  ports.[N].updated_at
    string    **参数解释**：
    端口的最近一次更新的时间。
    **取值范围**：
    UTC时间，格式: yyyy-MM-ddTHH:mm:ss。
  ports.[N].description
    string    **参数解释**：
    端口的描述信息。
    **取值范围**：
    0-255个字符，不能包含“<”和“>”。
  ports.[N].device_id
    string    **参数解释**：
    端口所属的设备ID。
    **取值范围**：
    带“-”的标准UUID格式。
  ports.[N].device_owner
    string    **参数解释**：
    端口所属的设备名称。
    **取值范围**：
    - network:dhcp, 表示DHCP服务
    - network:router_interface_distributed, 表示子网网关地址
    - compute:xxx, 表示云服务器网卡私有IP地址，其中XXX对应具体的可用区名称，例如compute:aa-bb-cc表示私有IP地址被可用区aa-bb-cc内的云服务器使用
    - neutron:VIP_PORT, 表示虚拟IP地址
    - neutron:LOADBALANCERV2, 表示共享型ELB
    - neutron:LOADBALANCERV3, 表示独享型ELB
    - network:endpoint_interface, 表示VPC终端节点
    - network:nat_gateway, 表示NAT网关
    - network:ucmp, 表示UCMP端口，为企业路由器服务所用
  ports.[N].ecs_flavor
    string    **参数解释**：
    标识此端口所属云服务器的flavor。
    **取值范围**：
    不涉及。
  ports.[N].id
    string    **参数解释**：
    端口的资源ID。
    **取值范围**：
    带“-”的标准UUID格式。
  ports.[N].instance_id
    string    **参数解释**：
    端口所属的云服务实例ID，例如RDS实例ID。
    **取值范围**：
    不涉及。
  ports.[N].instance_type
    string    **参数解释**：
    端口所属的云服务实例类型，例如“RDS”。
    **取值范围**：
    不涉及。
  ports.[N].mac_address
    string    **参数解释**：
    端口的MAC地址。
    **取值范围**：
    不涉及
  ports.[N].name
    string    **参数解释**：
    端口的名称。
    **取值范围**：
    默认为空，最大长度不超过255。
  ports.[N].port_security_enabled
    boolean    **参数解释**：
    端口的安全使能标记，如果不使能，则安全组和DHCP防欺骗不生效。
    **取值范围**：
    - true：使能端口安全。
    - false：未使能端口安全。
  ports.[N].private_ips.[N].subnet_cidr_id
    string    端口所属子网ID
  ports.[N].private_ips.[N].ip_address
    string    端口私有IP地址
  ports.[N].project_id
    string    **参数解释**：
    端口所属的项目ID。
    **取值范围**：
    不涉及。
  ports.[N].security_groups.[N]
    array<string>    **参数解释**：
    端口绑定的安全组列表。
    **取值范围**：
    不涉及。
  ports.[N].status
    string    **参数解释**：
    端口的状态。
    **取值范围**：
    - ACTIVE：端口处于活动状态，可以正常进行网络通信。
    - BUILD：端口正在创建或配置中。
    - DOWN：端口处于非活动状态，不能进行网络通信。Hana 硬直通虚拟机端口状态总为DOWN。
  ports.[N].tenant_id
    string    **参数解释**：
    端口所属的租户ID。
    **取值范围**：
    不涉及。
  ports.[N].virsubnet_id
    string    **参数解释**：
    端口所在的虚拟子网ID。
    **取值范围**：
    带“-”的标准UUID格式。
  ports.[N].vpc_id
    string    **参数解释**：
    端口所在的VPC的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  ports.[N].vpc_tenant_id
    string    **参数解释**：
    端口所在的VPC的租户ID。
    **取值范围**：
    不涉及。
  ports.[N].vtep_ip
    string    **参数解释**：
    端口的VTEP IP地址，即虚拟隧道端点的 IP 地址。
    **取值范围**：
    不涉及。
  ports.[N].enable_efi
    boolean    **参数解释**：
    是否使能efi，使能则表示端口支持vRoCE能力。
    **取值范围**：
    - true：使能efi。
    - false：未使能efi。
  ports.[N].scope
    string    **参数解释**：
    端口所在子网的作用域（边缘云场景）。
    **取值范围**：
    - center：表示作用域为中心。
    - {publicBorderGroup}：表示作用域为具体的公网边界组。公网边界组限制子网的可用区范围，可关联多个边缘可用区。
  ports.[N].zone_id
    string    **参数解释**：
    端口所属的可用分区的ID。
    **取值范围**：
    不涉及。
  ports.[N].binding:migration_info
    object    **参数解释**：
    端口迁移的目的节点信息，包括目的节点的binding:vif_details和binding:vif_type。
    **取值范围**：
    不涉及。
  ports.[N].extra_dhcp_opts.[N].opt_name
    string    **参数解释**：
    DHCP属性名称。在DHCP服务器为客户端分配IP地址时，传递的额外的控制信息或网络配置参数的名称。
    **取值范围**：
    不涉及。
  ports.[N].extra_dhcp_opts.[N].opt_value
    string    **参数解释**：
    DHCP属性值。在DHCP服务器为客户端分配IP地址时，传递的额外的控制信息或网络配置参数的值。
    **取值范围**：
    不涉及。
  ports.[N].position_type
    string    **参数解释**：
    边缘场景端口的位置类型。
    **取值范围**：
    默认值center。
  ports.[N].instance_info
    object    **参数解释**：
    端口绑定的实例信息。
    **取值范围**：
    不涉及。
  ports.[N].tags.[N].key
    string    **参数解释**：
    标签键。
    **取值范围**：
      - 最大长度128个unicode字符， key不能为空。
      - 同一资源的key不能重复。
      - 可以包含的字符范围：
    	- 英文字母
        - 数字
        - 特殊字符：下划线（_）、点（.）、冒号（:）、加号（+）、中划线（-）、等号（=）
        - 中文字符
  ports.[N].tags.[N].value
    string    **参数解释**：
    标签值。
    **取值范围**：
      - 每个值最大长度255个unicode字符，value可以为空。
      - 可以包含的字符范围：
    	- 英文字母
        - 数字
        - 特殊字符：下划线（_）、点（.）、冒号（:）、加号（+）、中划线（-）、等号（=）
        - 中文字符
  ports.[N].allowed_address_pairs.[N].ip_address
    string    功能说明：IP地址约束：不支持0.0.0.0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
  ports.[N].allowed_address_pairs.[N].mac_address
    string    功能说明：MAC地址
  request_id
    string    **参数解释**：
    请求ID。
    **取值范围**：
    不涉及。
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "b48145e3-3d89-4dbc-a2f3-98dfac3fbce5"
  },
  "ports": [
    {
      "admin_state_up": true,
      "allowed_address_pairs": [],
      "binding:host_id": "",
      "binding:migration_info": {},
      "binding:profile": {},
      "binding:vif_details": {},
      "binding:vif_type": "unbound",
      "binding:vnic_type": "normal",
      "created_at": "2025-11-27T02:19:40",
      "description": "",
      "device_id": "",
      "device_owner": "",
      "ecs_flavor": "",
      "enable_efi": false,
      "extra_dhcp_opts": [],
      "id": "b48145e3-3d89-4dbc-a2f3-98dfac3fbce5",
      "instance_id": "",
      "instance_type": "",
      "mac_address": "fa:16:3e:66:d5:93",
      "name": "port-1",
      "port_security_enabled": true,
      "position_type": "center",
      "private_ips": [
        {
          "ip_address": "192.168.23.213",
          "subnet_cidr_id": "0ab40e38-edd2-46ff-bfec-d092d417275b"
        }
      ],
      "project_id": "11e8dd119c77479db890e266e68c1ecf",
      "scope": "center",
      "security_groups": [
        "dc0c44a8-4336-4f6d-a31a-b299ff2f394b"
      ],
      "status": "DOWN",
      "tags": [],
      "updated_at": "2025-11-27T02:19:40",
      "virsubnet_id": "26c31230-6c2e-4dc3-b423-97ea75abac7c",
      "vpc_id": "1e8a8ea6-c641-4461-810c-5851868f98be",
      "vpc_tenant_id": "11e8dd119c77479db890e266e68c1ecf",
      "zone_id": ""
    },
    {
      "admin_state_up": true,
      "allowed_address_pairs": [
        {
          "ip_address": "1.1.1.1/0",
          "mac_address": "fa:16:3e:74:f9:04"
        }
      ],
      "binding:host_id": "",
      "binding:migration_info": {},
      "binding:profile": {},
      "binding:vif_details": {},
      "binding:vif_type": "unbound",
      "binding:vnic_type": "normal",
      "created_at": "2023-07-31T07:16:08",
      "description": "",
      "device_id": "",
      "device_owner": "",
      "ecs_flavor": "",
      "enable_efi": false,
      "extra_dhcp_opts": [],
      "id": "96af0e0b-b4cc-43b3-95b7-0860995bd09f",
      "instance_id": "",
      "instance_type": "",
      "mac_address": "fa:16:3e:74:f9:04",
      "name": "port-2",
      "port_security_enabled": true,
      "position_type": "center",
      "private_ips": [
        {
          "ip_address": "192.168.45.56",
          "subnet_cidr_id": "d369c69b-d648-4989-87be-e2c493d96f9b"
        }
      ],
      "project_id": "11e8dd119c77479db890e266e68c1ecf",
      "scope": "center",
      "security_groups": [
        "bec88803-676d-4f20-a0b2-e231e9474e80"
      ],
      "status": "DOWN",
      "tags": [],
      "updated_at": "2025-07-03T11:40:53",
      "virsubnet_id": "1bcac697-e9e4-4d46-bf53-02053a98e299",
      "vpc_id": "a86319e7-8c6e-4d3c-aebc-6227a19debcc",
      "vpc_tenant_id": "11e8dd119c77479db890e266e68c1ecf",
      "zone_id": ""
    }
  ],
  "request_id": "45c58a32dd0619b9ba6ee29fd1d09fa2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
