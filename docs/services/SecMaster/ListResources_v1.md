# ListResources

搜索资产列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/sa/resources/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    **参数解释：**
    语言，参考值：zh-cn、en-us
    **约束限制：**
    不涉及
    **取值范围：**
    zh-cn：中文环境
    en-us：英文环境
    **默认取值：**
    不涉及
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --condition.conditions.[N].data.[N]
    optional    array<string>    body    表达式内容
  --condition.conditions.[N].name
    optional    string    body    表达式名称
  --condition.logics.[N]
    optional    array<string>    body    表达式名称
  --from_date
    optional    string    body    搜索开始时间，例如：2023-02-20T00:00:00.000Z
  --limit
    optional    integer    body    分页大小
  --offset
    optional    integer    body    偏移量
  --order
    optional    string    body    排序方式：DESC | ASC
  --sort_by
    optional    string    body    排序字段：create_time | update_time
  --to_date
    optional    string    body    搜索结束时间，例如：2023-02-27T23:59:59.999Z
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ListResources/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListResources/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "condition": {
      "conditions": [
        {
          "data": [
            {}
          ],
          "name": "title"
        }
      ],
      "logics": [
        {}
      ]
    },
    "from_date": "2023-02-20T00:00:00.000Z",
    "limit": 10,
    "offset": 0,
    "order": "DESC",
    "sort_by": "create_time",
    "to_date": "2023-02-27T23:59:59.999Z"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster ListResources/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  message
    string    错误信息
  total
    integer    资产总数
  limit
    integer    分页大小
  offset
    integer    偏移量
  success
    boolean    是否成功
  data.[N].id
    string    资产id
  data.[N].name
    string    资产名称
  data.[N].provider
    string    资产来源，云服务名称(云上)，线下机房（IDC）
  data.[N].type
    string    资产类型, 比如ECS/VPC/EVS/IP/URL等
  data.[N].checksum
    string    资产详情校验码。
  data.[N].created
    string    资产创建时间。
  data.[N].provisioning_state
    string    资产操作状态。
  data.[N].environment.vendor_type
    string    环境供应商
  data.[N].environment.domain_id
    string    HWC special，资产归属
  data.[N].environment.region_id
    string    HWC special，全局服务"global"，资产归属
  data.[N].environment.project_id
    string    HWC special， 全局服务默认null， 资产归属
  data.[N].environment.ep_id
    string    HWC special，资产归属的企业项目id。
  data.[N].environment.ep_name
    string    HWC special，资产归属的企业项目名称。
  data.[N].environment.vendor_name
    string    OCA special，包含资产探针或资产提供商
  data.[N].environment.idc_name
    string    OCA special，线下机房名称
  data.[N].environment.idc_id
    string    OCA special，线下机房id
  data.[N].department.id
    string    资产所属部门名称id，若不填写为default
  data.[N].department.name
    string    资产所属部门名称
  data.[N].governance_user.type
    string    资产治理责任人类型
  data.[N].governance_user.name
    string    资产治理责任人名称，为空则忽略，不存在则创建
  data.[N].level
    integer    0: 测试 1： 一般   2： 关键资产
  data.[N].properties.hwc_ecs.id
    string    弹性云服务器ID，格式为UUID。
  data.[N].properties.hwc_ecs.name
    string    弹性云服务器名称。
  data.[N].properties.hwc_ecs.protected_status
    string    主机安全开启状态：OPEN | CLOSE
  data.[N].properties.hwc_ecs.description
    string    弹性云服务器的描述信息。
  data.[N].properties.hwc_ecs.status
    string    弹性云服务器状态。
    取值范围：
    ACTIVE、BUILD、ERROR、HARD_REBOOT、MIGRATING、REBOOT、REBUILD、RESIZE、REVERT_RESIZE、SHUTOFF、VERIFY_RESIZE、DELETED
  data.[N].properties.hwc_ecs.locked
    boolean    弹性云服务器是否为锁定状态。
    true：锁定
    false：未锁定
  data.[N].properties.hwc_ecs.enterprise_project_id
    string    弹性云服务器所属的企业项目ID。
  data.[N].properties.hwc_ecs.user_id
    string    创建弹性云服务器的用户ID，格式为UUID。
  data.[N].properties.hwc_ecs.project_id
    string    弹性云服务器所属项目id，格式为UUID。
  data.[N].properties.hwc_ecs.host_id
    string    弹性云服务器所在主机的主机ID。
  data.[N].properties.hwc_ecs.host_name
    string    弹性云服务器所在主机的主机名称。
  data.[N].properties.hwc_ecs.host_status
    string    云服务器所在主机状态。
    UP：服务正常
    UNKNOWN：状态未知
    DOWN：服务异常
    MAINTENANCE：维护状态
    空字符串：弹性云服务器无主机信息
  data.[N].properties.hwc_ecs.addresses.[N].version
    string    IP地址版本。
    “4”：代表IPv4。
    “6”：代表IPv6。
  data.[N].properties.hwc_ecs.addresses.[N].addr
    string    IP地址。
  data.[N].properties.hwc_ecs.addresses.[N].type
    string    IP地址类型。
    fixed：代表私有IP地址。
    floating：代表浮动IP地址
  data.[N].properties.hwc_ecs.addresses.[N].mac_addr
    string    MAC地址。
  data.[N].properties.hwc_ecs.addresses.[N].port_id
    string    IP地址对应的端口ID。
  data.[N].properties.hwc_ecs.addresses.[N].vpc_id
    string    所属虚拟私有云的ID。
  data.[N].properties.hwc_ecs.security_groups.[N].id
    string    安全组ID。
  data.[N].properties.hwc_ecs.security_groups.[N].name
    string    安全组名称或者UUID。
  data.[N].properties.hwc_ecs.availability_zone
    string    弹性云服务器所在可用区名称。
  data.[N].properties.hwc_ecs.flavor.id
    string    云服务器规格ID。
  data.[N].properties.hwc_ecs.flavor.name
    string    云服务器规格名称。
  data.[N].properties.hwc_ecs.flavor.disk
    string    该云服务器规格对应要求系统盘大小，0为不限制。
  data.[N].properties.hwc_ecs.flavor.vcpus
    string    该云服务器规格对应的CPU核数。
  data.[N].properties.hwc_ecs.flavor.ram
    string    该云服务器规格对应的内存大小，单位为MB。
  data.[N].properties.hwc_ecs.volumes_attached.[N].id
    string    磁盘ID，格式为UUID。
  data.[N].properties.hwc_ecs.volumes_attached.[N].delete_on_termination
    string    删除云服务器时是否一并删除该磁盘。
    true：是
    false：否
  data.[N].properties.hwc_ecs.volumes_attached.[N].boot_index
    string    云硬盘启动顺序。
    0为系统盘。
    非0为数据盘。
  data.[N].properties.hwc_ecs.volumes_attached.[N].device
    string    云硬盘挂载盘符，即磁盘挂载点。
  data.[N].properties.hwc_ecs.metadata.image_id
    string    云服务器操作系统对应的镜像ID。
  data.[N].properties.hwc_ecs.metadata.image_type
    string    镜像类型，目前支持：
    公共镜像（gold）
    私有镜像（private）
    共享镜像（shared）
  data.[N].properties.hwc_ecs.metadata.image_name
    string    云服务器操作系统对应的镜像名称。
  data.[N].properties.hwc_ecs.metadata.os_bit
    string    操作系统位数，一般取值为“32”或者“64”。
  data.[N].properties.hwc_ecs.metadata.os_type
    string    操作系统类型，取值为：Linux、Windows。
  data.[N].properties.hwc_ecs.metadata.vpc_id
    string    云服务器所属的虚拟私有云ID。
  data.[N].properties.hwc_ecs.metadata.resource_spec_code
    string    云服务器对应的资源规格。
  data.[N].properties.hwc_ecs.metadata.resource_type
    string    云服务器对应的资源类型。
    取值为“1”，代表资源类型为云服务器。
  data.[N].properties.hwc_ecs.metadata.agency_name
    string    委托的名称。
    委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为弹性云服务器提供访问云服务器的临时凭证。
  data.[N].properties.hwc_ecs.updated
    string    弹性云服务器最近一次更新时间，例如开机、关机、重启等操作。
    时间格式例如：2019-05-22T03:30:52Z
  data.[N].properties.hwc_ecs.created
    string    弹性云服务器创建时间。
    时间格式例如：2019-05-22T03:19:19Z
  data.[N].properties.hwc_ecs.key_name
    string    弹性云服务器使用的密钥对名称。
  data.[N].properties.hwc_ecs.scheduler_hints.group.[N]
    array<string>    云服务器组ID，UUID格式。
    云服务器组的ID可以从控制台或者参考查询云服务器组列表获取。
  data.[N].properties.hwc_ecs.scheduler_hints.tenancy.[N]
    array<string>    在指定的专属主机或者共享主机上创建弹性云服务器。
    参数值为shared或者dedicated。
  data.[N].properties.hwc_ecs.scheduler_hints.dedicated_host_id.[N]
    array<string>    专属主机的ID。
    说明：
    专属主机的ID仅在tenancy为dedicated时生效。
  data.[N].properties.hwc_ecs.hypervisor.hypervisor_type
    string    虚拟化类型。
  data.[N].properties.hwc_ecs.hypervisor.csd_hypervisor
    string    预留属性。
  data.[N].properties.hwc_eip.id
    string    弹性公网IP唯一标识
  data.[N].properties.hwc_eip.alias
    string    弹性公网IP名称
  data.[N].properties.hwc_eip.protected_status
    string    DDoss或CFW开启状态：OPEN | CLOSE
  data.[N].properties.hwc_eip.project_id
    string    项目ID
  data.[N].properties.hwc_eip.enterprise_project_id
    string    企业项目ID。
  data.[N].properties.hwc_eip.ip_version
    integer    IP版本信息
    取值范围：
    4：公网IP地址为public_ip_address地址
    6：公网IP地址为public_ipv6_address地址
  data.[N].properties.hwc_eip.public_ip_address
    string    弹性公网IP或者IPv6端口的地址
  data.[N].properties.hwc_eip.public_ipv6_address
    string    IPv4时无此字段，IPv6时为申请到的弹性公网IP
  data.[N].properties.hwc_eip.publicip_pool_name
    string    弹性公网IP的网络类型, 包括公共池类型，如5_bgp/5_sbgp...，和用户购买的专属池。
  data.[N].properties.hwc_eip.publicip_pool_id
    string    公网IP所属网络的ID，publicip_pool_name对应的网络ID
  data.[N].properties.hwc_eip.status
    string    弹性公网IP的状态
    取值范围：
    FREEZED：冻结
    BIND_ERROR：绑定失败
    BINDING：绑定中
    PENDING_DELETE：释放中
    PENDING_CREATE：创建中
    NOTIFYING：创建中
    NOTIFY_DELETE：释放中
    PENDING_UPDATE：更新中
    DOWN：未绑定
    ACTIVE：绑定
    ELB：绑定ELB
    VPN：绑定VPN
    ERROR：失败
  data.[N].properties.hwc_eip.description
    string    弹性公网IP描述信息
  data.[N].properties.hwc_eip.tags.[N]
    array<string>    功能说明：用户标签。（默认不显示）
  data.[N].properties.hwc_eip.type
    string    弹性公网IP类型
    枚举值：
    EIP
    DUALSTACK
    DUALSTACK_SUBNET
  data.[N].properties.hwc_eip.vnic.private_ip_address
    string    私网IP地址
  data.[N].properties.hwc_eip.vnic.device_id
    string    端口所属设备ID
  data.[N].properties.hwc_eip.vnic.device_owner
    string    设备所属
    取值范围：合法设备所属
    network:dhcp
    network:VIP_PORT
    network:router_interface_distributed
    network:router_centralized_snat
    约束：不支持设置和更新,由系统自动维护
  data.[N].properties.hwc_eip.vnic.vpc_id
    string    虚拟私有云ID
  data.[N].properties.hwc_eip.vnic.port_id
    string    端口ID
  data.[N].properties.hwc_eip.vnic.port_profile
    string    端口profile信息
  data.[N].properties.hwc_eip.vnic.mac
    string    端口MAC地址
  data.[N].properties.hwc_eip.vnic.vtep
    string    VTEP IP
  data.[N].properties.hwc_eip.vnic.vni
    string    VXLAN ID
  data.[N].properties.hwc_eip.vnic.instance_id
    string    端口所属实例ID,例如RDS实例ID
  data.[N].properties.hwc_eip.vnic.instance_type
    string    端口所属实例类型,例如“RDS”
  data.[N].properties.hwc_eip.bandwidth.id
    string    带宽ID
  data.[N].properties.hwc_eip.bandwidth.size
    integer    带宽大小
    取值范围：默认5Mbit/s~2000Mbit/s
  data.[N].properties.hwc_eip.bandwidth.share_type
    string    带宽类型，标识是否是共享带宽
    取值范围：
    PER：独享带宽
    WHOLE：共享带宽
    约束：其中IPv6暂不支持WHOLE类型带宽。
  data.[N].properties.hwc_eip.bandwidth.name
    string    带宽名称
  data.[N].properties.hwc_eip.lock_status
    string    记录公网IP当前的冻结状态
    约束：metadata类型，标识欠费冻结、公安冻结
    取值范围：
    police
    locked
  data.[N].properties.hwc_eip.associate_instance_type
    string    公网IP绑定的实例类型
    取值范围：
    PORT
    NATGW
    ELB
    ELBV1
    VPN
    null
  data.[N].properties.hwc_eip.associate_instance_id
    string    公网IP绑定的实例ID
  data.[N].properties.hwc_eip.allow_share_bandwidth_types.[N]
    array<string>    表示此publicip可以加入的共享带宽类型列表，如果为空列表，则表示该 publicip不能加入任何共享带宽
    约束：publicip只能加入到有该带宽类型的共享带宽中
  data.[N].properties.hwc_eip.created_at
    string    资产创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ssZ
  data.[N].properties.hwc_eip.updated_at
    string    资产更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ssZ
  data.[N].properties.hwc_eip.public_border_group
    string    表示中心站点资产或者边缘站点资产
    取值范围： center、边缘站点名称
    约束：publicip只能绑定该字段相同的资产
  data.[N].properties.hwc_vpc.id
    string    VPC对应的唯一标识
  data.[N].properties.hwc_vpc.name
    string    VPC对应的名称
  data.[N].properties.hwc_vpc.description
    string    VPC的描述信息
  data.[N].properties.hwc_vpc.protected_status
    string    CFW开启或安全组规则配置状态：OPEN | CLOSE
  data.[N].properties.hwc_vpc.cidr
    string    VPC下可用子网的范围
    取值范围：
    10.0.0.0/8~10.255.255.240/28
    172.16.0.0/12 ~ 172.31.255.240/28
    192.168.0.0/16 ~ 192.168.255.240/28
    不指定cidr时，默认值为“”
    约束：必须是ipv4 cidr格式，例如:192.168.0.0/16
  data.[N].properties.hwc_vpc.extend_cidrs.[N]
    array<string>    VPC的扩展网段
    约束：目前只支持ipv4
  data.[N].properties.hwc_vpc.status
    string    VPC对应的状态
    取值范围：
    PENDING：创建中
    ACTIVE：创建成功
  data.[N].properties.hwc_vpc.project_id
    string    VPC所属的项目ID
  data.[N].properties.hwc_vpc.enterprise_project_id
    string    VPC所属的企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  data.[N].properties.hwc_vpc.created_at
    string    VPC创建时间
    取值范围：UTC时间格式，yyyy-MM-ddTHH:mm:ss
  data.[N].properties.hwc_vpc.updated_at
    string    VPC更新时间
    取值范围：UTC时间格式，yyyy-MM-ddTHH:mm:ss
  data.[N].properties.hwc_vpc.cloud_resources.[N].resource_type
    string    资产类型
  data.[N].properties.hwc_vpc.cloud_resources.[N].resource_count
    integer    资产数量
  data.[N].properties.hwc_vpc.tags.[N].key
    string    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做字符集校验)，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后半角空格。
  data.[N].properties.hwc_vpc.tags.[N].values.[N]
    array<string>    值列表。每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。
    value可为空数组但不可缺省。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  data.[N].properties.hwc_subnet.id
    string    安全组对应的唯一标识
  data.[N].properties.hwc_subnet.name
    string    安全组名称
  data.[N].properties.hwc_subnet.description
    string    安全组的描述信息
  data.[N].properties.hwc_subnet.project_id
    string    安全组所属的项目ID
  data.[N].properties.hwc_subnet.created_at
    string    安全组创建时间
    取值范围：UTC时间格式，yyyy-MM-ddTHH:mm:ss
  data.[N].properties.hwc_subnet.updated_at
    string    安全组更新时间
    取值范围：UTC时间格式，yyyy-MM-ddTHH:mm:ss
  data.[N].properties.hwc_subnet.enterprise_project_id
    string    安全组所属的企业项目ID。
    取值范围：最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
  data.[N].properties.hwc_subnet.security_group_rules.[N].id
    string    安全组规则对应的唯一标识
    取值范围：带“-”的标准UUID格式
  data.[N].properties.hwc_subnet.security_group_rules.[N].description
    string    安全组规则的描述信息
  data.[N].properties.hwc_subnet.security_group_rules.[N].security_group_id
    string    安全组规则所属的安全组ID
  data.[N].properties.hwc_subnet.security_group_rules.[N].direction
    string    安全组规则的出入控制方向
    取值范围：
    ingress 表示入方向
    egress 表示出方向
  data.[N].properties.hwc_subnet.security_group_rules.[N].protocol
    string    协议类型
    取值范围：icmp、tcp、udp、icmpv6或IP协议号
    约束：为空表示支持所有协议。协议为icmpv6时，网络类型应该为IPv6；协议为icmp时，网络类型应该为IPv4
  data.[N].properties.hwc_subnet.security_group_rules.[N].ethertype
    string    IP地址协议类型
    取值范围：IPv4，IPv6
    约束：不填默认值为IPv4
  data.[N].properties.hwc_subnet.security_group_rules.[N].multiport
    string    端口取值范围
    取值范围：支持和单端口(80)，连续端口(1-30)以及不连续端口(22,3389,80)
  data.[N].properties.hwc_subnet.security_group_rules.[N].action
    string    安全组规则生效策略
    取值范围：
    allow表示允许
    deny表示拒绝
    约束：默认值为deny
  data.[N].properties.hwc_subnet.security_group_rules.[N].priority
    integer    优先级
    取值范围：1~100，1代表最高优先级
  data.[N].properties.hwc_subnet.security_group_rules.[N].remote_group_id
    string    远端安全组ID，表示该安全组内的流量允许或拒绝
    取值范围：租户下存在的安全组ID
    约束：与remote_ip_prefix，remote_address_group_id功能互斥
  data.[N].properties.hwc_subnet.security_group_rules.[N].remote_ip_prefix
    string    远端IP地址，
    当direction是egress时，为虚拟机访问端的地址
    当direction是ingress时，为访问虚拟机的地址
    取值范围：IP地址，或者cidr格式
    约束：与remote_group_id、remote_address_group_id互斥
  data.[N].properties.hwc_subnet.security_group_rules.[N].remote_address_group_id
    string    远端地址组ID
    取值范围：租户下存在的地址组ID
    约束：与remote_ip_prefix，remote_group_id功能互斥
  data.[N].properties.hwc_subnet.security_group_rules.[N].created_at
    string    安全组规则创建时间
    取值范围：UTC时间格式，yyyy-MM-ddTHH:mm:ss
  data.[N].properties.hwc_subnet.security_group_rules.[N].updated_at
    string    安全组规则更新时间
    取值范围：UTC时间格式，yyyy-MM-ddTHH:mm:ss
  data.[N].properties.hwc_subnet.security_group_rules.[N].project_id
    string    安全组规则所属项目ID
  data.[N].properties.hwc_rds.id
    string    实例ID。
  data.[N].properties.hwc_rds.name
    string    创建的实例名称。
  data.[N].properties.hwc_rds.protected_status
    string    DBSS开启状态：OPEN | CLOSE
  data.[N].properties.hwc_rds.status
    string    实例状态。
    取值：
    值为“BUILD”，表示实例正在创建。
    值为“ACTIVE”，表示实例正常。
    值为“FAILED”，表示实例异常。
    值为“FROZEN”，表示实例冻结。
    值为“MODIFYING”，表示实例正在扩容。
    值为“REBOOTING”，表示实例正在重启。
    值为“RESTORING”，表示实例正在恢复。
    值为“MODIFYING INSTANCE TYPE”，表示实例正在转主备。
    值为“SWITCHOVER”，表示实例正在主备切换。
    值为“MIGRATING”，表示实例正在迁移。
    值为“BACKING UP”，表示实例正在进行备份。
    值为“MODIFYING DATABASE PORT”，表示实例正在修改数据库端口。
    值为“STORAGE FULL”，表示实例磁盘空间满。
  data.[N].properties.hwc_rds.alias
    string    实例的备注信息。
  data.[N].properties.hwc_rds.private_ips.[N]
    array<string>    实例内网IP地址列表。弹性云服务器创建成功后该值存在，其他情况下为空字符串。
  data.[N].properties.hwc_rds.private_dns_names.[N]
    array<string>    实例内网域名列表。实例创建成功后，需要手动申请内网域名，否则查询内网域名为空。
  data.[N].properties.hwc_rds.public_ips.[N]
    array<string>    实例外网IP地址列表。
  data.[N].properties.hwc_rds.port
    integer    数据库端口号。
    RDS for MySQL数据库端口设置范围为1024～65535（其中12017和33071被RDS系统占用不可设置）。
    RDS for PostgreSQL数据库端口修改范围为2100～9500。
    RDS for SQL Server实例的端口设置范围为1433和2100~9500（其中5355和5985不可设置。对于2017 EE、2017 SE、2017 Web版，5050、5353和5986不可设置）。
    当不传该参数时，默认端口如下：
    
    RDS for MySQL默认3306。
    RDS for PostgreSQL默认5432。
    RDS for SQL Server默认1433。
  data.[N].properties.hwc_rds.enable_ssl
    boolean    实例开启SSL标志。
    取值为“true”：表示实例已开启SSL。
    取值为“false”：表示实例未开启SSL。
  data.[N].properties.hwc_rds.type
    string    实例类型，取值为“Single”，“Ha”或“Replica”, "Enterprise"，分别对应于单机实例、主备实例、只读实例、分布式实例（企业版）。
  data.[N].properties.hwc_rds.ha.replication_mode
    string    备机同步参数。
    
    取值：非空。
    
    RDS for MySQL为“async”或“semisync”。
    RDS for PostgreSQL为“async”或“sync”。
    RDS for Microsoft SQL Server为“sync”。
    说明：
    “async”为异步模式。
    “semisync”为半同步模式。
    “sync”为同步模式。
  data.[N].properties.hwc_rds.region
    string    实例所在区域。
  data.[N].properties.hwc_rds.datastore.type
    string    数据库引擎，不区分大小写：
    MySQL
    PostgreSQL
    SQLServer
  data.[N].properties.hwc_rds.datastore.version
    string    数据库版本。
  data.[N].properties.hwc_rds.datastore.complete_version
    string    数据库完整版本号。仅在数据库引擎是“PostgreSQL”时返回。
  data.[N].properties.hwc_rds.created
    string    创建时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
    说明：创建时返回值为空，数据库实例创建成功后该值不为空。
  data.[N].properties.hwc_rds.updated
    string    更新时间，格式与“created”字段对应格式完全相同。
    说明：创建时返回值为空，数据库实例创建成功后该值不为空。
  data.[N].properties.hwc_rds.db_user_name
    string    默认用户名。
  data.[N].properties.hwc_rds.vpc_id
    string    虚拟私有云ID。
  data.[N].properties.hwc_rds.subnet_id
    string    子网的网络ID信息。
  data.[N].properties.hwc_rds.security_group_id
    string    安全组ID。
  data.[N].properties.hwc_rds.flavor_ref
    string    规格码。
  data.[N].properties.hwc_rds.cpu
    string    CPU大小。例如，1表示1U。
  data.[N].properties.hwc_rds.mem
    string    内存大小（单位：GB）。
  data.[N].properties.hwc_rds.volume.type
    string    磁盘类型。
  data.[N].properties.hwc_rds.volume.size
    integer    磁盘大小。
  data.[N].properties.hwc_rds.tags.[N].key
    string    键。最大长度128个unicode字符。 key不能为空。(搜索时不对此参数做字符集校验)，key不能为空或者空字符串，不能为空格，校验和使用之前先trim 前后半角空格。
  data.[N].properties.hwc_rds.tags.[N].values.[N]
    array<string>    值列表。每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。
    value可为空数组但不可缺省。
    如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。
  data.[N].properties.hwc_rds.enterprise_project_id
    string    企业项目标签ID。
  data.[N].properties.hwc_rds.project_id
    string    项目ID
  data.[N].properties.hwc_rds.switch_strategy
    string    数据库切换策略。取值为“reliability”或“availability”，分别对应于可靠性优先和可用性优先。
  data.[N].properties.hwc_rds.read_only_by_user
    boolean    用户设置的实例只读状态。仅支持RDS for MySQL引擎。
    true，表示该实例被设置为只读状态。
    false，表示该实例未被设置为只读状态。
  data.[N].properties.hwc_rds.backup_strategy.start_time
    string    备份时间段。自动备份将在该时间段内触发。
    当前时间指UTC时间。
  data.[N].properties.hwc_rds.backup_strategy.keep_days
    integer    已生成的备份文件可以保存的天数。
    取值范围：0～732。为0时，表示未设置自动备份策略或备份策略已关闭。如果需要延长保留时间请联系客服人员申请，自动备份最长可以保留2562天。
  data.[N].properties.hwc_rds.maintenance_window
    string    可维护时间窗，为UTC时间。
  data.[N].properties.hwc_rds.nodes.[N].id
    string    节点ID。
  data.[N].properties.hwc_rds.nodes.[N].name
    string    节点名称。
  data.[N].properties.hwc_rds.nodes.[N].role
    string    节点类型，取值为“master”、“slave”或“readreplica”，分别对应于主节点、备节点和只读节点。
  data.[N].properties.hwc_rds.nodes.[N].status
    string    节点状态。
  data.[N].properties.hwc_rds.nodes.[N].availability_zone
    string    可用区。
  data.[N].properties.hwc_rds.related_instance.[N].id
    string    关联实例id。
  data.[N].properties.hwc_rds.related_instance.[N].type
    string    关联实例类型。
    “replica_of”对应于“主实例”。
    “replica”对应于“只读实例”。
  data.[N].properties.hwc_rds.disk_encryption_id
    string    磁盘加密密钥ID。
  data.[N].properties.hwc_rds.time_zone
    string    时区。
  data.[N].properties.hwc_rds.backup_used_space
    number    备份空间使用量，单位GB。
    该字段仅用于查询指定RDS for SQL Server单个实例信息时返回。
  data.[N].properties.hwc_rds.storage_used_space
    number    磁盘空间使用量，单位GB。
    该字段仅用于查询指定RDS for SQL Server单个实例信息时返回。
  data.[N].properties.hwc_rds.associated_with_ddm
    boolean    是否已被DDM实例关联。
  data.[N].properties.hwc_rds.max_iops
    integer    实例磁盘的最大IOPS值。
    当前该字段仅对于SQL Server引擎实例返回。
  data.[N].properties.hwc_rds.expiration_time
    string    实例的到期时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    仅包周期场景返回。
  data.[N].properties.hwc_domain.domain_name
    string    域名名称
  data.[N].properties.hwc_domain.expire_date
    string    域名到期时间，eg：2023-01-10
  data.[N].properties.hwc_domain.status
    string    域名服务状态
  data.[N].properties.hwc_domain.audit_status
    string    域名实名认证状态。
    取值范围：
    NONAUDIT：未实名认证
    SUCCEED：已实名认证
    FAILED：实名认证失败
    AUDITING：实名认证审核中
  data.[N].properties.hwc_domain.audit_unpass_reason
    string    域名实名认证失败原因
  data.[N].properties.hwc_domain.transfer_status
    string    过户状态
  data.[N].properties.hwc_domain.reg_type
    string    注册类型
    取值范围：
    PERSONAL：个人
    COMPANY：企业
  data.[N].properties.hwc_domain.privacy_protection
    string    是否开启隐私保护
  data.[N].properties.hwc_domain.name_server.[N]
    array<string>    域名服务器列表
  data.[N].properties.hwc_domain.credential_type
    string    证件类型
  data.[N].properties.hwc_domain.credential_id
    string    证件号码
  data.[N].properties.hwc_domain.registrar
    string    域名所属注册商
  data.[N].properties.hwc_domain.contact.[N].email
    string    邮箱地址
  data.[N].properties.hwc_domain.contact.[N].register
    string    域名所有者
  data.[N].properties.hwc_domain.contact.[N].contact_name
    string    联系人
  data.[N].properties.hwc_domain.contact.[N].phone_num
    string    联系电话
  data.[N].properties.hwc_domain.contact.[N].province
    string    省份
  data.[N].properties.hwc_domain.contact.[N].city
    string    城市
  data.[N].properties.hwc_domain.contact.[N].address
    string    通讯地址
  data.[N].properties.hwc_domain.contact.[N].zip_code
    string    邮编
  data.[N].properties.website.value
    string    网站url
  data.[N].properties.website.main_domain
    string    主域名
  data.[N].properties.website.protected_status
    string    WAF开启状态：OPEN | CLOSE
  data.[N].properties.website.is_public
    boolean    外网或内网
    true：外网
    false: 内网
  data.[N].properties.website.remark
    string    网站备注
  data.[N].properties.website.name_server.[N]
    array<string>    网站服务器列表
  data.[N].properties.website.extend_properties.mac_addr
    string    mac地址
  data.[N].properties.oca_ip.value
    string    资产值
  data.[N].properties.oca_ip.version
    string    资产类型：
     ipv4、ipv6
  data.[N].properties.oca_ip.network.is_public
    boolean    外网或内网
    true：外网
    false: 内网
  data.[N].properties.oca_ip.network.partition
    string    网络分区：OM/PSZ/DMZ
  data.[N].properties.oca_ip.network.plane
    string    网络平面（线下有自己的代号）
  data.[N].properties.oca_ip.network.vxlan_id
    string    虚拟网络ID
  data.[N].properties.oca_ip.remark
    string    资产备注
  data.[N].properties.oca_ip.name
    string    资产名称，默认为资产值
  data.[N].properties.oca_ip.relative_value
    string    相对值，如资产为ipv4，则为对应的ipv6
  data.[N].properties.oca_ip.server_room
    string    机房
  data.[N].properties.oca_ip.server_rack
    string    机柜
  data.[N].properties.oca_ip.data_center.latitude
    number    纬度
  data.[N].properties.oca_ip.data_center.longitude
    number    经度
  data.[N].properties.oca_ip.data_center.city_code
    string    城市编码
  data.[N].properties.oca_ip.data_center.country_code
    string    国家编码
  data.[N].properties.oca_ip.mac_addr
    string    mac地址
  data.[N].properties.oca_ip.important
    string    重要等级0 ：不重要 1：重要
  data.[N].properties.oca_ip.extend_properties.device.type
    string    设备类型
  data.[N].properties.oca_ip.extend_properties.device.model
    string    设备型号
  data.[N].properties.oca_ip.extend_properties.device.vendor.name
    string    供应名称
  data.[N].properties.oca_ip.extend_properties.device.vendor.is_xc
    boolean    供应商是否是国产
  data.[N].properties.oca_ip.extend_properties.system.family
    string    系统类型
  data.[N].properties.oca_ip.extend_properties.system.name
    string    系统名称
  data.[N].properties.oca_ip.extend_properties.system.version
    string    系统版本
  data.[N].properties.oca_ip.extend_properties.system.vendor.name
    string    供应名称
  data.[N].properties.oca_ip.extend_properties.system.vendor.is_xc
    boolean    供应商是否是国产
  data.[N].properties.oca_ip.extend_properties.services.[N].port
    integer    应用对应端口
  data.[N].properties.oca_ip.extend_properties.services.[N].protocol
    string    协议
  data.[N].properties.oca_ip.extend_properties.services.[N].name
    string    应用名称
  data.[N].properties.oca_ip.extend_properties.services.[N].version
    string    应用版本
  data.[N].properties.oca_ip.extend_properties.services.[N].vendor.name
    string    供应名称
  data.[N].properties.oca_ip.extend_properties.services.[N].vendor.is_xc
    boolean    供应商是否是国产
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "00000000",
  "data": [
    {
      "checksum": "a1b2*****90",
      "created": "2025-03-15T08:20:00Z",
      "environment": {
        "domain_id": "ac74*****f4",
        "ep_id": "0000*****00",
        "ep_name": "default",
        "idc_id": "id**01",
        "idc_name": "Be**-A",
        "project_id": "1564*****a6",
        "region_id": "region_a",
        "vendor_name": "on-p*****v3",
        "vendor_type": "OCA"
      },
      "governance_user": {
        "name": "li**om"
      },
      "id": "OCAo*****55",
      "level": 1,
      "name": "on-p*****00",
      "properties": {},
      "provider": "oca",
      "provisioning_state": "Succeeded",
      "type": "device"
    }
  ],
  "message": "",
  "success": true,
  "total": 6
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
