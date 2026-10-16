# ShowServer

查询弹性云服务器的详细信息。

该接口支持查询弹性云服务器的计费方式，以及是否被冻结。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/{{server_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
```

## 请求示例

```bash
hcloud ECS ShowServer --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server.capacity_reservation_id
    string    容量预留ID
  server.capacity_reservation_specification.id
    string    目标容量预留ID
  server.capacity_reservation_specification.preference
    string    实例启动的私有池容量选项
  server.spod_id
    string    共池裸机按整机柜发放的同一批次的批创ID
  server.enclave_options.enabled
    boolean    -
  server.status
    string    弹性云服务器状态。
    
    取值范围：
    
    ACTIVE、BUILD、DELETED、ERROR、HARD_REBOOT、MIGRATING、PAUSED、REBOOT、REBUILD、RESIZE、REVERT_RESIZE、SHUTOFF、SHELVED、SHELVED_OFFLOADED、SOFT_DELETED、SUSPENDED、VERIFY_RESIZE
    
    弹性云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)
  server.updated
    string    弹性云服务器更新时间。
    
    时间格式例如：2019-05-22T03:30:52Z
  server.auto_terminate_time
    string    弹性云服务器定时删除时间。
    
    时间格式例如：2020-01-19T03:30:52Z
  server.hostId
    string    弹性云服务器所在主机的主机ID。
  server.OS-EXT-SRV-ATTR:host
    string    弹性云服务器所在主机的主机名称。
  server.addresses.{*}.[N].version
    string    IP地址版本。
    
    - “4”：代表IPv4。
    - “6”：代表IPv6。
  server.addresses.{*}.[N].primary
    boolean    是否主网卡。
    
    - true：是主网卡
    - false：辅助网卡
  server.addresses.{*}.[N].addr
    string    IP地址。
  server.addresses.{*}.[N].OS-EXT-IPS:type
    string    IP地址类型。
    
    - fixed：代表私有IP地址。
    - floating：代表浮动IP地址。
  server.addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC地址。
  server.addresses.{*}.[N].OS-EXT-IPS:port_id
    string    IP地址对应的端口ID。
  server.key_name
    string    弹性云服务器使用的密钥对名称。
  server.image.id
    string    镜像id
  server.OS-EXT-STS:task_state
    string    扩展属性，弹性云服务器当前任务的状态。
    
    取值范围请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)表3。
  server.OS-EXT-STS:vm_state
    string    扩展属性，弹性云服务器当前状态。
    
    云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)。
  server.OS-EXT-SRV-ATTR:instance_name
    string    扩展属性，弹性云服务器别名。
  server.OS-EXT-SRV-ATTR:hypervisor_hostname
    string    扩展属性，弹性云服务器所在虚拟化主机名。
  server.flavor.id
    string    弹性云服务器规格ID。
  server.flavor.name
    string    弹性云服务器规格名称。
  server.flavor.disk
    string    该云服务器规格对应要求系统盘大小，0为不限制。此字段在本系统中无效。
  server.flavor.vcpus
    string    该云服务器规格对应的CPU核数。
  server.flavor.ram
    string    该云服务器规格对应的内存大小，单位为MB。
  server.flavor.gpus.[N].name
    string    GPU设备名称。
  server.flavor.gpus.[N].count
    integer    GPU设备数量。
  server.flavor.gpus.[N].memory_mb
    integer    GPU设备的内存，单位为MB。
  server.flavor.asic_accelerators.[N].name
    string    ASIC设备名称。
  server.flavor.asic_accelerators.[N].count
    integer    ASIC设备数量。
  server.flavor.asic_accelerators.[N].memory_mb
    integer    ASIC设备的内存，单位为MB。
  server.id
    string    弹性云服务器ID，格式为UUID。
  server.security_groups.[N].name
    string    安全组名称或者UUID。
  server.security_groups.[N].id
    string    安全组ID。
  server.OS-EXT-AZ:availability_zone
    string    扩展属性，弹性云服务器所在可用区名称。
  server.user_id
    string    创建弹性云服务器的用户ID，格式为UUID。
  server.name
    string    弹性云服务器名称。
  server.created
    string    弹性云服务器创建时间。
    
    时间格式例如：2019-05-22T03:19:19Z
  server.tenant_id
    string    弹性云服务器所属租户ID，即项目id，和project_id表示相同的概念，格式为UUID。
  server.OS-DCF:diskConfig
    string    扩展属性， diskConfig的类型。
    
    - MANUAL，镜像空间不会扩展。
    - AUTO，系统盘镜像空间会自动扩展为与flavor大小一致。
  server.accessIPv4
    string    预留属性。
  server.accessIPv6
    string    预留属性。
  server.fault
    object    弹性云服务器故障信息。
    
    可选参数，在弹性云服务器状态为ERROR且存在异常的情况下返回。
  server.progress
    integer    弹性云服务器进度。
  server.OS-EXT-STS:power_state
    integer    扩展属性，弹性云服务器电源状态。
  server.config_drive
    string    config drive信息。
  server.metadata.{*}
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
  server.OS-SRV-USG:launched_at
    string    弹性云服务器启动时间。时间格式例如：2019-05-22T03:23:59.000000
  server.OS-SRV-USG:terminated_at
    string    弹性云服务器删除时间。
    
    时间格式例如：2019-05-22T03:23:59.000000
  server.os-extended-volumes:volumes_attached.[N].id
    string    磁盘ID，格式为UUID。
  server.os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    删弹性云服务器时是否一并删除该磁盘。
    
    - true：是
    - false：否
    微版本2.3及以上版本支持。
  server.os-extended-volumes:volumes_attached.[N].bootIndex
    string    启动标识，“0”代表启动盘，“-1“代表非启动盘。
  server.os-extended-volumes:volumes_attached.[N].device
    string    云硬盘挂载盘符，即磁盘挂载点。
  server.description
    string    弹性云服务器的描述信息。
  server.host_status
    string    nova-compute状态。
    
    - UP：服务正常
    - UNKNOWN：状态未知
    - DOWN：服务异常
    - MAINTENANCE：维护状态
    - 空字符串：弹性云服务器无主机信息
  server.OS-EXT-SRV-ATTR:hostname
    string    弹性云服务器的主机名。
  server.OS-EXT-SRV-ATTR:reservation_id
    string    批量创建场景，弹性云服务器的预留ID。
  server.OS-EXT-SRV-ATTR:launch_index
    integer    批量创建场景，弹性云服务器的启动顺序。
  server.OS-EXT-SRV-ATTR:kernel_id
    string    若使用AMI格式的镜像，则表示kernel image的UUID；否则，留空。
  server.OS-EXT-SRV-ATTR:ramdisk_id
    string    若使用AMI格式镜像，则表示ramdisk image的UUID；否则，留空。
  server.OS-EXT-SRV-ATTR:root_device_name
    string    弹性云服务器系统盘的设备名称。
  server.OS-EXT-SRV-ATTR:user_data
    string    创建弹性云服务器时指定的user_data。
  server.locked
    boolean    弹性云服务器是否为锁定状态。
    
    - true：锁定
    - false：未锁定
  server.tags.[N]
    array<string>    弹性云服务器标签。
  server.os:scheduler_hints.group.[N]
    array<string>    反亲和性组信息。
    
    UUID格式。
  server.os:scheduler_hints.tenancy.[N]
    array<string>    在专属主机或共享池中创建弹性云服务器。默认为在共享池创建。值为： shared或dedicated。
    
    - shared：表示共享池。
    - dedicated:表示专属主机。
    
    创建与查询此值均有效。
  server.os:scheduler_hints.dedicated_host_id.[N]
    array<string>    专属主机ID。
    
    此属性仅在tenancy值为dedicated时有效。
    
    不指定此属性，系统将自动分配租户可自动放置弹性云服务器的专属主机。
    
    创建与查询此值均有效。
  server.enterprise_project_id
    string    弹性云服务器所属的企业项目ID。
  server.sys_tags.[N].key
    string    系统标签的Key值。
  server.sys_tags.[N].value
    string    系统标签的value值。
  server.cpu_options.hw:cpu_threads
    integer    CPU超线程数， 决定CPU是否开启超线程。取值范围：1，2。
    
    - 1: 关闭超线程。
    - 2: 打开超线程。
    
    取值不能大于flavor中的   hw:cpu_threads，并且目标flavor配置需满足 "hw:cpu_policy": "dedicated","hw:cpu_threads": "2"需要同时满足如下条件，才能设置为“关闭超线程”
    
    - 只能在实例创建或者resize时指定。
    - 只有目标flavor的extra_specs参数：
    - 存在“hw:cpu_policy”并取值为“dedicated”。
    - 存在“hw:cpu_threads”并取值为“2”。
  server.security_options.secure_boot_enabled
    boolean    是否支持安全启动 true:支持安全启动 false:不支持安全启动 默认值：false
  server.security_options.tpm_enabled
    boolean    是否支持vtpm启动 true:支持vtpm启动 false:不支持vtpm启动 默认值：false
  server.hypervisor.hypervisor_type
    string    hypervisor类型
  server.hypervisor.csd_hypervisor
    string    hypervisor csd信息
  server.network_interfaces.[N].port_id
    string    网卡端口id
  server.network_interfaces.[N].primary
    boolean    是否是主网卡
  server.network_interfaces.[N].ip_addresses.[N]
    array<string>    ipv4地址
  server.network_interfaces.[N].ipv6_addresses.[N]
    array<string>    ipv6地址
  server.network_interfaces.[N].subnet_id
    string    子网id
  server.network_interfaces.[N].association.public_ip_address
    string    网卡绑定的eipId
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server": {
    "OS-DCF:diskConfig": "AUTO",
    "OS-EXT-AZ:availability_zone": "cn-north-1c",
    "OS-EXT-SRV-ATTR:host": "pod01.cn-north-1c",
    "OS-EXT-SRV-ATTR:hostname": "ecs-test",
    "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova022@36",
    "OS-EXT-SRV-ATTR:instance_name": "instance-0048a91b",
    "OS-EXT-SRV-ATTR:kernel_id": "",
    "OS-EXT-SRV-ATTR:launch_index": 0,
    "OS-EXT-SRV-ATTR:ramdisk_id": "",
    "OS-EXT-SRV-ATTR:reservation_id": "r-3zhpg60n",
    "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
    "OS-EXT-SRV-ATTR:user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiRMRDdOT2IkdjdxQTRseTEzMWREMlBVYkYzbE5VOWNJNy5sYmpqcUI0LnUzNk9BWmM3N1dqSFRuOXdTVU1qZXoxWXdtQXBvUHVSSFhWcTluR3BsdkVlcEtnNmY3ODEnIHwgY2hwYXNzd2QgLWU7",
    "OS-EXT-STS:power_state": 4,
    "OS-EXT-STS:task_state": null,
    "OS-EXT-STS:vm_state": "stopped",
    "OS-SRV-USG:launched_at": "2019-07-15T11:31:09.000000",
    "OS-SRV-USG:terminated_at": null,
    "accessIPv4": "",
    "accessIPv6": "",
    "addresses": {
      "140fd038-c4ae-4c32-ac07-34b525eb6b95": [
        {
          "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:09:31:dc",
          "OS-EXT-IPS:port_id": "4b5fe243-2f5f-4c68-9eb2-8af3a5368bea",
          "OS-EXT-IPS:type": "fixed",
          "addr": "192.168.0.219",
          "version": "4"
        }
      ]
    },
    "auto_terminate_time": "2021-01-12T23:34:02Z",
    "config_drive": "",
    "created": "2019-07-15T11:30:52Z",
    "description": "zbo-test",
    "enterprise_project_id": "0",
    "fault": null,
    "flavor": {
      "asic_accelerators": [],
      "disk": "0",
      "gpus": [],
      "id": "s3.xlarge.4",
      "name": "s3.xlarge.4",
      "ram": "16384",
      "vcpus": "4"
    },
    "hostId": "31397656d6b318d01431f60c481d8425dc58eb421d237a385ceb80ee",
    "host_status": "UP",
    "id": "0f58c8dc-4a78-42e6-9811-565679de8e9e",
    "image": {
      "id": "04c6329c-ad97-4b0e-be4d-2d8e2dce8427"
    },
    "key_name": null,
    "locked": false,
    "metadata": {
      "agency_name": "zbo-test-ecs",
      "cascaded.instance_extrainfo": "pcibridge:1",
      "charging_mode": "0",
      "image_name": "CentOS 7.5 64bit",
      "metering.image_id": "04c6329c-ad97-4b0e-be4d-2d8e2dce8427",
      "metering.imagetype": "gold",
      "metering.resourcespeccode": "s3.xlarge.4.linux",
      "metering.resourcetype": "1",
      "os_bit": "64",
      "os_type": "Linux",
      "vpc_id": "140fd038-c4ae-4c32-ac07-34b525eb6b95",
      "zbo": "test"
    },
    "name": "ecs-test",
    "os-extended-volumes:volumes_attached": [
      {
        "bootIndex": "0",
        "delete_on_termination": "true",
        "device": "/dev/vda",
        "id": "2f5b14ed-2889-4d92-aeab-f03771f827a5"
      }
    ],
    "os:scheduler_hints": {
      "group": [
        "be4204e7-0b04-4e14-9782-c5f574917fdf"
      ]
    },
    "progress": null,
    "security_groups": [
      {
        "name": "sg-1e22"
      }
    ],
    "status": "SHUTOFF",
    "sys_tags": [
      {
        "key": "_sys_enterprise_project_id",
        "value": "0"
      }
    ],
    "tags": [
      "test"
    ],
    "tenant_id": "743b4c0428d94531b9f2add666646666",
    "updated": "2019-08-13T01:21:02Z",
    "user_id": "05498fe56b8010d41f7fc01e280b6666"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
