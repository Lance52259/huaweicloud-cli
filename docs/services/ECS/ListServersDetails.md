# ListServersDetails

根据用户请求条件从数据库筛选、查询所有的弹性云服务器，并关联相关表获取到弹性云服务器的详细信息。

该接口支持查询弹性云服务器计费方式，以及是否被冻结。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    查询绑定某个企业项目的弹性云服务器。
    
    若需要查询当前用户所有企业项目绑定的弹性云服务，请传参all_granted_eps。
  --flavor
    optional    string    query    云服务器规格ID,已上线的规格请参见《弹性云服务器用户指南》的“实例和应用场景”章节。
  --ip
    optional    string    query    IPv4地址过滤结果，匹配规则为模糊匹配。
  --ip_eq
    optional    string    query    IPv4地址过滤结果，匹配规则为精确匹配。
  --limit
    optional    integer    query    查询返回云服务器当前页面的大小。每页默认值是25，最多返回1000台云服务器的信息。
  --marker
    optional    string    query    以单页最后一条server的id作为分页标记。
  --name
    optional    string    query    云服务器名称，匹配规则为模糊匹配。
  --not-tags
    optional    string    query    查询tag字段中不包含该值的云服务器。
  --offset
    optional    integer    query    页码。
    当前页面数，默认为1，取值范围大于等于0。
    当取值为0时，系统默认返回第1页，与取值为1时相同。
    建议设置该参数大于等于1。
  --reservation_id
    optional    string    query    批量创建弹性云服务器时，指定返回的ID，用于查询本次批量创建的弹性云服务器。
  --server_id
    optional    string    query    云服务器ID，格式为UUID，匹配规则为精确匹配
    
    示例: server_id=id1,id2
    
    说明：
    在使用server_id作为过滤条件时，不能同时使用其他过滤条件。如果同时指定server_id及其他过滤条件，则以server_id条件为准，其他过滤条件会被忽略
    当server_id中含有不存在的云服务器ID时，返回的响应参数中该云服务器ID对应的servers结构体中除了id和fault其它字段均为null
    为了避免API的URI过长，建议一次查询的server_id个数不超过100个
  --status
    optional    string    query    云服务器状态。
    
    取值范围：
    
    ACTIVE， BUILD，DELETED，ERROR，HARD_REBOOT，MIGRATING，REBOOT，RESIZE，REVERT_RESIZE，SHELVED，SHELVED_OFFLOADED，SHUTOFF，UNKNOWN，VERIFY_RESIZE
    
    只有管理员可以使用“deleted”状态过滤查询已经删除的弹性云服务器。
    
    弹性云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)
  --tags
    optional    string    query    查询tag字段中包含该值的云服务器。
```

## 请求示例

1. 执行 `hcloud ECS ListServersDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ListServersDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "flavor": "value",
    "ip": "value",
    "ip_eq": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "not-tags": "value",
    "offset": 1,
    "reservation_id": "value",
    "server_id": "value",
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud ECS ListServersDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    弹性云服务器的列表总数。
  servers.[N].capacity_reservation_id
    string    容量预留ID
  servers.[N].capacity_reservation_specification.id
    string    目标容量预留ID
  servers.[N].capacity_reservation_specification.preference
    string    实例启动的私有池容量选项
  servers.[N].spod_id
    string    共池裸机按整机柜发放的同一批次的批创ID
  servers.[N].enclave_options.enabled
    boolean    -
  servers.[N].status
    string    弹性云服务器状态。
    
    取值范围：
    
    ACTIVE、BUILD、DELETED、ERROR、HARD_REBOOT、MIGRATING、PAUSED、REBOOT、REBUILD、RESIZE、REVERT_RESIZE、SHUTOFF、SHELVED、SHELVED_OFFLOADED、SOFT_DELETED、SUSPENDED、VERIFY_RESIZE
    
    弹性云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)
  servers.[N].updated
    string    弹性云服务器更新时间。
    
    时间格式例如：2019-05-22T03:30:52Z
  servers.[N].auto_terminate_time
    string    弹性云服务器定时删除时间。
    
    时间格式例如：2020-01-19T03:30:52Z
  servers.[N].hostId
    string    弹性云服务器所在主机的主机ID。
  servers.[N].OS-EXT-SRV-ATTR:host
    string    弹性云服务器所在主机的主机名称。
  servers.[N].addresses.{*}.[N].version
    string    IP地址版本。
    
    - “4”：代表IPv4。
    - “6”：代表IPv6。
  servers.[N].addresses.{*}.[N].primary
    boolean    是否主网卡。
    
    - true：是主网卡
    - false：辅助网卡
  servers.[N].addresses.{*}.[N].addr
    string    IP地址。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    IP地址类型。
    
    - fixed：代表私有IP地址。
    - floating：代表浮动IP地址。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC地址。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:port_id
    string    IP地址对应的端口ID。
  servers.[N].key_name
    string    弹性云服务器使用的密钥对名称。
  servers.[N].image.id
    string    镜像id
  servers.[N].OS-EXT-STS:task_state
    string    扩展属性，弹性云服务器当前任务的状态。
    
    取值范围请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)表3。
  servers.[N].OS-EXT-STS:vm_state
    string    扩展属性，弹性云服务器当前状态。
    
    云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)。
  servers.[N].OS-EXT-SRV-ATTR:instance_name
    string    扩展属性，弹性云服务器别名。
  servers.[N].OS-EXT-SRV-ATTR:hypervisor_hostname
    string    扩展属性，弹性云服务器所在虚拟化主机名。
  servers.[N].flavor.id
    string    弹性云服务器规格ID。
  servers.[N].flavor.name
    string    弹性云服务器规格名称。
  servers.[N].flavor.disk
    string    该云服务器规格对应要求系统盘大小，0为不限制。此字段在本系统中无效。
  servers.[N].flavor.vcpus
    string    该云服务器规格对应的CPU核数。
  servers.[N].flavor.ram
    string    该云服务器规格对应的内存大小，单位为MB。
  servers.[N].flavor.gpus.[N].name
    string    GPU设备名称。
  servers.[N].flavor.gpus.[N].count
    integer    GPU设备数量。
  servers.[N].flavor.gpus.[N].memory_mb
    integer    GPU设备的内存，单位为MB。
  servers.[N].flavor.asic_accelerators.[N].name
    string    ASIC设备名称。
  servers.[N].flavor.asic_accelerators.[N].count
    integer    ASIC设备数量。
  servers.[N].flavor.asic_accelerators.[N].memory_mb
    integer    ASIC设备的内存，单位为MB。
  servers.[N].id
    string    弹性云服务器ID，格式为UUID。
  servers.[N].security_groups.[N].name
    string    安全组名称或者UUID。
  servers.[N].security_groups.[N].id
    string    安全组ID。
  servers.[N].OS-EXT-AZ:availability_zone
    string    扩展属性，弹性云服务器所在可用区名称。
  servers.[N].user_id
    string    创建弹性云服务器的用户ID，格式为UUID。
  servers.[N].name
    string    弹性云服务器名称。
  servers.[N].created
    string    弹性云服务器创建时间。
    
    时间格式例如：2019-05-22T03:19:19Z
  servers.[N].tenant_id
    string    弹性云服务器所属租户ID，即项目id，和project_id表示相同的概念，格式为UUID。
  servers.[N].OS-DCF:diskConfig
    string    扩展属性， diskConfig的类型。
    
    - MANUAL，镜像空间不会扩展。
    - AUTO，系统盘镜像空间会自动扩展为与flavor大小一致。
  servers.[N].accessIPv4
    string    预留属性。
  servers.[N].accessIPv6
    string    预留属性。
  servers.[N].fault
    object    弹性云服务器故障信息。
    
    可选参数，在弹性云服务器状态为ERROR且存在异常的情况下返回。
  servers.[N].progress
    integer    弹性云服务器进度。
  servers.[N].OS-EXT-STS:power_state
    integer    扩展属性，弹性云服务器电源状态。
  servers.[N].config_drive
    string    config drive信息。
  servers.[N].metadata.{*}
    string    弹性云服务器元数据。
    
    > 说明：
    > 
    > 元数据包含系统默认添加字段和用户设置的字段。
    
    系统默认添加字段
    
    1. charging_mode
    云服务器的计费类型。
    
    - “0”：按需计费（即postPaid-后付费方式）。
    - “1”：按包年包月计费（即prePaid-预付费方式）。"2"：竞价实例计费
    
    2. metering.order_id
    按“包年/包月”计费的云服务器对应的订单ID。
    
    3. metering.product_id
    按“包年/包月”计费的云服务器对应的产品ID。
    
    4. vpc_id
    云服务器所属的虚拟私有云ID。
    
    5. EcmResStatus
    云服务器的冻结状态。
    
    - normal：云服务器正常状态（未被冻结）。
    - freeze：云服务器被冻结。
    
    > 当云服务器被冻结或者解冻后，系统默认添加该字段，且该字段必选。
    
    6. metering.image_id
    云服务器操作系统对应的镜像ID
    
    7.  metering.imagetype
    镜像类型，目前支持：
    
    - 公共镜像（gold）
    - 私有镜像（private）
    - 共享镜像（shared）
    
    8. metering.resourcespeccode
    云服务器对应的资源规格。
    
    9. image_name
    云服务器操作系统对应的镜像名称。
    
    10. os_bit
    操作系统位数，一般取值为“32”或者“64”。
    
    11. lockCheckEndpoint
    回调URL，用于检查弹性云服务器的加锁是否有效。
    
    - 如果有效，则云服务器保持锁定状态。
    - 如果无效，解除锁定状态，删除失效的锁。
    
    12. lockSource
    弹性云服务器来自哪个服务。订单加锁（ORDER）
    
    13. lockSourceId
    弹性云服务器的加锁来自哪个ID。lockSource为“ORDER”时，lockSourceId为订单ID。
    
    14. lockScene
    弹性云服务器的加锁类型。
    
    - 按需转包周期（TO_PERIOD_LOCK）
    
    15. virtual_env_type
    
    - IOS镜像创建虚拟机，"virtual_env_type": "IsoImage" 属性；
    - 非IOS镜像创建虚拟机，在19.5.0版本以后创建的虚拟机将不会添加virtual_env_type 属性，而在此之前的版本创建的虚拟机可能会返回"virtual_env_type": "FusionCompute"属性 。
    
    > virtual_env_type属性不允许用户增加、删除和修改。
    
    16. metering.resourcetype
    云服务器对应的资源类型。
    
    17. os_type
    操作系统类型，取值为：Linux、Windows。
    
    18. cascaded.instance_extrainfo
    系统内部虚拟机扩展信息。
    
    19. __support_agent_list
    云服务器是否支持企业主机安全、主机监控。
    
    - “hss”：企业主机安全
    -  “ces”：主机监控
    
    20. agency_name
    委托的名称。
    
    委托是由租户管理员在统一身份认证服务（Identity and Access Management，IAM）上创建的，可以为弹性云服务器提供访问云服务的临时凭证。
  servers.[N].OS-SRV-USG:launched_at
    string    弹性云服务器启动时间。时间格式例如：2019-05-22T03:23:59.000000
  servers.[N].OS-SRV-USG:terminated_at
    string    弹性云服务器删除时间。
    
    时间格式例如：2019-05-22T03:23:59.000000
  servers.[N].os-extended-volumes:volumes_attached.[N].id
    string    磁盘ID，格式为UUID。
  servers.[N].os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    删弹性云服务器时是否一并删除该磁盘。
    
    - true：是
    - false：否
    微版本2.3及以上版本支持。
  servers.[N].os-extended-volumes:volumes_attached.[N].bootIndex
    string    启动标识，“0”代表启动盘，“-1“代表非启动盘。
  servers.[N].os-extended-volumes:volumes_attached.[N].device
    string    云硬盘挂载盘符，即磁盘挂载点。
  servers.[N].description
    string    弹性云服务器的描述信息。
  servers.[N].host_status
    string    nova-compute状态。
    
    - UP：服务正常
    - UNKNOWN：状态未知
    - DOWN：服务异常
    - MAINTENANCE：维护状态
    - 空字符串：弹性云服务器无主机信息
  servers.[N].OS-EXT-SRV-ATTR:hostname
    string    弹性云服务器的主机名。
  servers.[N].OS-EXT-SRV-ATTR:reservation_id
    string    批量创建场景，弹性云服务器的预留ID。
  servers.[N].OS-EXT-SRV-ATTR:launch_index
    integer    批量创建场景，弹性云服务器的启动顺序。
  servers.[N].OS-EXT-SRV-ATTR:kernel_id
    string    若使用AMI格式的镜像，则表示kernel image的UUID；否则，留空。
  servers.[N].OS-EXT-SRV-ATTR:ramdisk_id
    string    若使用AMI格式镜像，则表示ramdisk image的UUID；否则，留空。
  servers.[N].OS-EXT-SRV-ATTR:root_device_name
    string    弹性云服务器系统盘的设备名称。
  servers.[N].OS-EXT-SRV-ATTR:user_data
    string    创建弹性云服务器时指定的user_data。
  servers.[N].locked
    boolean    弹性云服务器是否为锁定状态。
    
    - true：锁定
    - false：未锁定
  servers.[N].tags.[N]
    array<string>    弹性云服务器标签。
  servers.[N].os:scheduler_hints.group.[N]
    array<string>    反亲和性组信息。
    
    UUID格式。
  servers.[N].os:scheduler_hints.tenancy.[N]
    array<string>    在专属主机或共享池中创建弹性云服务器。默认为在共享池创建。值为： shared或dedicated。
    
    - shared：表示共享池。
    - dedicated:表示专属主机。
    
    创建与查询此值均有效。
  servers.[N].os:scheduler_hints.dedicated_host_id.[N]
    array<string>    专属主机ID。
    
    此属性仅在tenancy值为dedicated时有效。
    
    不指定此属性，系统将自动分配租户可自动放置弹性云服务器的专属主机。
    
    创建与查询此值均有效。
  servers.[N].enterprise_project_id
    string    弹性云服务器所属的企业项目ID。
  servers.[N].sys_tags.[N].key
    string    系统标签的Key值。
  servers.[N].sys_tags.[N].value
    string    系统标签的value值。
  servers.[N].cpu_options.hw:cpu_threads
    integer    CPU超线程数， 决定CPU是否开启超线程。取值范围：1，2。
    
    - 1: 关闭超线程。
    - 2: 打开超线程。
    
    取值不能大于flavor中的   hw:cpu_threads，并且目标flavor配置需满足 "hw:cpu_policy": "dedicated","hw:cpu_threads": "2"需要同时满足如下条件，才能设置为“关闭超线程”
    
    - 只能在实例创建或者resize时指定。
    - 只有目标flavor的extra_specs参数：
    - 存在“hw:cpu_policy”并取值为“dedicated”。
    - 存在“hw:cpu_threads”并取值为“2”。
  servers.[N].security_options.secure_boot_enabled
    boolean    是否支持安全启动 true:支持安全启动 false:不支持安全启动 默认值：false
  servers.[N].security_options.tpm_enabled
    boolean    是否支持vtpm启动 true:支持vtpm启动 false:不支持vtpm启动 默认值：false
  servers.[N].hypervisor.hypervisor_type
    string    hypervisor类型
  servers.[N].hypervisor.csd_hypervisor
    string    hypervisor csd信息
  servers.[N].network_interfaces.[N].port_id
    string    网卡端口id
  servers.[N].network_interfaces.[N].primary
    boolean    是否是主网卡
  servers.[N].network_interfaces.[N].ip_addresses.[N]
    array<string>    ipv4地址
  servers.[N].network_interfaces.[N].ipv6_addresses.[N]
    array<string>    ipv6地址
  servers.[N].network_interfaces.[N].subnet_id
    string    子网id
  servers.[N].network_interfaces.[N].association.public_ip_address
    string    网卡绑定的eipId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 5,
  "servers": [
    {
      "OS-DCF:diskConfig": "MANUAL",
      "OS-EXT-AZ:availability_zone": "az1.dc1",
      "OS-EXT-SRV-ATTR:host": "az1.dc1",
      "OS-EXT-SRV-ATTR:hostname": "ecs-test",
      "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova001@248",
      "OS-EXT-SRV-ATTR:instance_name": "instance-000ffcfa",
      "OS-EXT-SRV-ATTR:kernel_id": "",
      "OS-EXT-SRV-ATTR:launch_index": 0,
      "OS-EXT-SRV-ATTR:ramdisk_id": "",
      "OS-EXT-SRV-ATTR:reservation_id": "r-luu05mkl",
      "OS-EXT-SRV-ATTR:root_device_name": "/dev/sda",
      "OS-EXT-STS:power_state": 1,
      "OS-EXT-STS:vm_state": "active",
      "OS-SRV-USG:launched_at": "2018-06-19T07:47:17.173337",
      "accessIPv4": "",
      "accessIPv6": "",
      "addresses": {
        "0dae26c9-9a70-4392-93f3-87d53115d171": [
          {
            "addr": "192.168.0.116",
            "version": "4"
          }
        ]
      },
      "config_drive": "",
      "created": "2018-06-19T07:44:24Z",
      "description": "ecs-test01",
      "enterprise_project_id": "0",
      "flavor": {
        "asic_accelerators": [],
        "disk": "0",
        "gpus": [],
        "id": "c1.xlarge",
        "name": "c1.xlarge",
        "ram": "4096",
        "vcpus": "4"
      },
      "hostId": "309fc3c650ff6a1c9b20b975315f531814c3a512d8f3f5ffabb076fc",
      "host_status": "UP",
      "id": "9f819649-1f7c-44ea-a315-7aa6706de50b",
      "key_name": "KeyPair-3e89",
      "locked": false,
      "metadata": {
        "charging_mode": "0",
        "image_name": "HEC_Public_Cloudinit_CentOS_7.4_64bit",
        "metering.image_id": "af60e0d5-6952-4f3d-b0ed-31bb19d4a692",
        "metering.imagetype": "gold",
        "metering.resourcespeccode": "c1.xlarge.linux",
        "os_bit": "64",
        "os_type": "Linux",
        "vpc_id": "0dae26c9-9a70-4392-93f3-87d53115d171"
      },
      "name": "ecs-test01",
      "os:scheduler_hints": {},
      "progress": 0,
      "status": "ACTIVE",
      "tags": [],
      "tenant_id": "13c67a214ced4afb88d911ae4bd56666",
      "updated": "2018-06-19T07:49:49Z",
      "user_id": "71dff1b123b54093a00af1cb98c76666"
    },
    {
      "OS-DCF:diskConfig": "MANUAL",
      "OS-EXT-AZ:availability_zone": "az1.dc1",
      "OS-EXT-SRV-ATTR:host": "az1.dc1",
      "OS-EXT-SRV-ATTR:hostname": "ecs-5471",
      "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova001@248",
      "OS-EXT-SRV-ATTR:instance_name": "instance-000ff19f",
      "OS-EXT-SRV-ATTR:kernel_id": "",
      "OS-EXT-SRV-ATTR:launch_index": 0,
      "OS-EXT-SRV-ATTR:ramdisk_id": "",
      "OS-EXT-SRV-ATTR:reservation_id": "r-3my5zkz1",
      "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
      "OS-EXT-STS:power_state": 1,
      "OS-EXT-STS:vm_state": "active",
      "OS-SRV-USG:launched_at": "2018-06-15T08:56:59.017321",
      "accessIPv4": "",
      "accessIPv6": "",
      "addresses": {
        "0dae26c9-9a70-4392-93f3-87d53115d171": [
          {
            "addr": "192.168.0.243",
            "version": "4"
          }
        ]
      },
      "auto_terminate_time": "2021-01-12T23:34:02Z",
      "config_drive": "",
      "created": "2018-06-15T08:56:24Z",
      "description": "ecs-5471",
      "enterprise_project_id": "0",
      "flavor": {
        "asic_accelerators": [],
        "disk": "0",
        "gpus": [],
        "id": "s2.small.1",
        "name": "s2.small.1",
        "ram": "1024",
        "vcpus": "1"
      },
      "hostId": "309fc3c650ff6a1c9b20b975315f531814c3a512d8f3f5ffabb076fc",
      "host_status": "UP",
      "id": "c93a6639-5ca5-484f-9d1e-3c9a645c8286",
      "key_name": "KeyPair-3e89",
      "locked": false,
      "metadata": {
        "charging_mode": "1",
        "image_name": "HEC_Public_Cloudinit_CentOS_7.4_64bit",
        "metering.image_id": "af60e0d5-6952-4f3d-b0ed-31bb19d4a692",
        "metering.imagetype": "gold",
        "metering.order_id": "CS1806151652ACIDD",
        "metering.product_id": "00301-184015-0--0",
        "metering.resourcespeccode": "s2.small.1.linux",
        "os_bit": "64",
        "os_type": "Linux",
        "vpc_id": "0dae26c9-9a70-4392-93f3-87d53115d171"
      },
      "name": "ecs-5471",
      "os:scheduler_hints": {},
      "progress": 0,
      "status": "ACTIVE",
      "tags": [],
      "tenant_id": "13c67a214ced4afb88d911ae4bd56666",
      "updated": "2018-06-15T08:59:37Z",
      "user_id": "7ab967cfe70d4bada0b5d4aaadc46666"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
