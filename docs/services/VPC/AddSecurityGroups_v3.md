# AddSecurityGroups

端口插入安全组

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ports/{{port_id}}/insert-security-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --port_id
    required    string    path    端口的唯一标识
  --port.security_groups.[N]
    required    array<string>    body    功能说明：安全组的ID列表；例如："security_groups": ["a0608cbf-d047-4f54-8b28-cd7b59853fff"]
  --dry_run
    optional    boolean    body    功能说明：是否只预检此次请求
    取值范围：
    -true：发送检查请求，不会执行端口插入安全组。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应码202。
    -false（默认值）：发送正常请求，并直接执行端口插入安全组。
  --port.index
    optional    integer    body    安全组插入的位置，从0开始计数。
    举例：
    1. 要插入到已关联安全组列表的首位，index=0；
    2. 要插入到已关联安全组列表的第n个安全组后面，index=n。
    默认插入到端口已关联的安全组列表末尾。
```

## 请求示例

1. 执行 `hcloud VPC AddSecurityGroups/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC AddSecurityGroups/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "port": {
      "index": 1,
      "security_groups": [
        {}
      ]
    }
  },
  "path": {
    "port_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud VPC AddSecurityGroups/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  port.admin_state_up
    boolean    **参数解释**：
    端口的管理状态。
    **取值范围**：
    true，false，默认值true。
  port.binding:host_id
    string    **参数解释**：
    端口所在的主机ID。
    **取值范围**：
    不涉及。
  port.binding:profile
    object    **参数解释**：
    端口的用户自定义信息。
    **取值范围**：
    不涉及。
  port.binding:vif_details.primary_interface
    boolean    **参数解释**：
    表示该网卡是否为云服务器的主网卡。
    **取值范围**：
    - true：该网卡是云服务器的主网卡。
    - false：该网卡不是云服务器的主网卡。
  port.binding:vif_details.port_filter
    boolean    **参数解释**：
    表示该网络服务提供端口过滤特性，如安全组和反MAC/IP欺骗。
    **取值范围**：
    - true：提供端口过滤特性。
    - false：未提供端口过滤特性。
  port.binding:vif_details.ovs_hybrid_plug
    boolean    **参数解释**：
    是否为ovs/bridge混合模式。
    **取值范围**：
    - true：ovs/bridge混合模式。
    - false：非ovs/bridge混合模式。
  port.binding:vif_details.vlan_id
    integer    **参数解释**：
    辅助弹性网卡的vlan ID。
    **取值范围**：
    不涉及。
  port.binding:vif_details.parent_id
    string    **参数解释**：
    辅助弹性网卡的宿主网卡ID。
    **取值范围**：
    不涉及。
  port.binding:vif_details.parent_device_id
    string    **参数解释**：
    辅助弹性网卡的宿主网卡所属的设备ID。
    **取值范围**：
    不涉及。
  port.binding:vif_type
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
  port.binding:vnic_type
    string    **参数解释**：
    绑定的vNIC类型。
    **取值范围**：
    - normal: 软交换。
    - direct: SRIOV硬直通（不支持）。
    - baremetal：用于裸金属服务器。
  port.created_at
    string    **参数解释**：
    端口的创建时间。
    **取值范围**：
    UTC时间，格式: yyyy-MM-ddTHH:mm:ss。
  port.updated_at
    string    **参数解释**：
    端口的最近一次更新的时间。
    **取值范围**：
    UTC时间，格式: yyyy-MM-ddTHH:mm:ss。
  port.description
    string    **参数解释**：
    端口的描述信息。
    **取值范围**：
    0-255个字符，不能包含“<”和“>”。
  port.device_id
    string    **参数解释**：
    端口所属的设备ID。
    **取值范围**：
    带“-”的标准UUID格式。
  port.device_owner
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
  port.ecs_flavor
    string    **参数解释**：
    标识此端口所属云服务器的flavor。
    **取值范围**：
    不涉及。
  port.id
    string    **参数解释**：
    端口的资源ID。
    **取值范围**：
    带“-”的标准UUID格式。
  port.instance_id
    string    **参数解释**：
    端口所属的云服务实例ID，例如RDS实例ID。
    **取值范围**：
    不涉及。
  port.instance_type
    string    **参数解释**：
    端口所属的云服务实例类型，例如“RDS”。
    **取值范围**：
    不涉及。
  port.mac_address
    string    **参数解释**：
    端口的MAC地址。
    **取值范围**：
    不涉及
  port.name
    string    **参数解释**：
    端口的名称。
    **取值范围**：
    默认为空，最大长度不超过255。
  port.port_security_enabled
    boolean    **参数解释**：
    端口的安全使能标记，如果不使能，则安全组和DHCP防欺骗不生效。
    **取值范围**：
    - true：使能端口安全。
    - false：未使能端口安全。
  port.private_ips.[N].subnet_cidr_id
    string    端口所属子网ID
  port.private_ips.[N].ip_address
    string    端口私有IP地址
  port.project_id
    string    **参数解释**：
    端口所属的项目ID。
    **取值范围**：
    不涉及。
  port.security_groups.[N]
    array<string>    **参数解释**：
    端口绑定的安全组列表。
    **取值范围**：
    不涉及。
  port.status
    string    **参数解释**：
    端口的状态。
    **取值范围**：
    - ACTIVE：端口处于活动状态，可以正常进行网络通信。
    - BUILD：端口正在创建或配置中。
    - DOWN：端口处于非活动状态，不能进行网络通信。Hana 硬直通虚拟机端口状态总为DOWN。
  port.tenant_id
    string    **参数解释**：
    端口所属的租户ID。
    **取值范围**：
    不涉及。
  port.virsubnet_id
    string    **参数解释**：
    端口所在的虚拟子网ID。
    **取值范围**：
    带“-”的标准UUID格式。
  port.vpc_id
    string    **参数解释**：
    端口所在的VPC的ID。
    **取值范围**：
    带“-”的标准UUID格式。
  port.vpc_tenant_id
    string    **参数解释**：
    端口所在的VPC的租户ID。
    **取值范围**：
    不涉及。
  port.vtep_ip
    string    **参数解释**：
    端口的VTEP IP地址，即虚拟隧道端点的 IP 地址。
    **取值范围**：
    不涉及。
  port.enable_efi
    boolean    **参数解释**：
    是否使能efi，使能则表示端口支持vRoCE能力。
    **取值范围**：
    - true：使能efi。
    - false：未使能efi。
  port.scope
    string    **参数解释**：
    端口所在子网的作用域（边缘云场景）。
    **取值范围**：
    - center：表示作用域为中心。
    - {publicBorderGroup}：表示作用域为具体的公网边界组。公网边界组限制子网的可用区范围，可关联多个边缘可用区。
  port.zone_id
    string    **参数解释**：
    端口所属的可用分区的ID。
    **取值范围**：
    不涉及。
  port.binding:migration_info
    object    **参数解释**：
    端口迁移的目的节点信息，包括目的节点的binding:vif_details和binding:vif_type。
    **取值范围**：
    不涉及。
  port.extra_dhcp_opts.[N].opt_name
    string    **参数解释**：
    DHCP属性名称。在DHCP服务器为客户端分配IP地址时，传递的额外的控制信息或网络配置参数的名称。
    **取值范围**：
    不涉及。
  port.extra_dhcp_opts.[N].opt_value
    string    **参数解释**：
    DHCP属性值。在DHCP服务器为客户端分配IP地址时，传递的额外的控制信息或网络配置参数的值。
    **取值范围**：
    不涉及。
  port.position_type
    string    **参数解释**：
    边缘场景端口的位置类型。
    **取值范围**：
    默认值center。
  port.instance_info
    object    **参数解释**：
    端口绑定的实例信息。
    **取值范围**：
    不涉及。
  port.tags.[N].key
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
  port.tags.[N].value
    string    **参数解释**：
    标签值。
    **取值范围**：
      - 每个值最大长度255个unicode字符，value可以为空。
      - 可以包含的字符范围：
    	- 英文字母
        - 数字
        - 特殊字符：下划线（_）、点（.）、冒号（:）、加号（+）、中划线（-）、等号（=）
        - 中文字符
  port.allowed_address_pairs.[N].ip_address
    string    功能说明：IP地址约束：不支持0.0.0.0如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
  port.allowed_address_pairs.[N].mac_address
    string    功能说明：MAC地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "port": {
    "admin_state_up": true,
    "allowed_address_pairs": [],
    "binding:host_id": "",
    "binding:migration_info": {},
    "binding:profile": {},
    "binding:vif_details": {},
    "binding:vif_type": "unbound",
    "binding:vnic_type": "normal",
    "created_at": "2023-05-10T01:35:02",
    "description": "",
    "device_id": "",
    "device_owner": "",
    "ecs_flavor": "",
    "enable_efi": false,
    "extra_dhcp_opts": [],
    "id": "99fd0c77-56b4-4bf6-8365-df352e45d5fc",
    "instance_id": "",
    "instance_info": null,
    "instance_type": "",
    "mac_address": "fa:16:3e:1f:17:df",
    "name": "",
    "port_security_enabled": true,
    "position_type": "center",
    "private_ips": [
      {
        "ip_address": "192.168.158.228",
        "subnet_cidr_id": "ffe98087-6d4f-45cd-988b-1c87f75d2d53"
      }
    ],
    "project_id": "f5dab68cd75740e68c599e9af5fe0aed",
    "scope": "center",
    "security_groups": [
      "567be4e3-d171-46ce-9e8a-c15e91cfe86a",
      "8edd3747-ccd4-49a1-82b9-a165eec314b4",
      "6c2d4540-3b7d-4207-a319-a7231b439995",
      "4940b983-5992-4663-bed9-d1d1e15d1009"
    ],
    "status": "DOWN",
    "tags": [],
    "updated_at": "2023-05-10T01:35:02",
    "virsubnet_id": "3847b263-2370-45c0-8236-38a1de568049",
    "vpc_id": null,
    "vpc_tenant_id": null,
    "vtep_ip": null,
    "zone_id": ""
  },
  "request_id": "458691c0-7db2-43d8-9400-053800c5ff53"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
