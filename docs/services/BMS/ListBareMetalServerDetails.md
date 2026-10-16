# ListBareMetalServerDetails

获取裸金属服务器详细信息，该接口支持查询裸金属服务器的计费方式，以及是否被冻结

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/baremetalservers/{{server_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    裸金属服务器ID
```

## 请求示例

```bash
hcloud BMS ListBareMetalServerDetails --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server.id
    string    裸金属服务器ID，格式为UUID
  server.user_id
    string    创建裸金属服务器的用户ID，格式为UUID。
  server.name
    string    裸金属服务器名称
  server.created
    string    裸金属服务器创建时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T03:30:52Z
  server.updated
    string    裸金属服务器更新时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T04:30:52Z
  server.tenant_id
    string    裸金属服务器所属租户ID，格式为UUID。该参数和project_id表示相同的概念。
  server.hostId
    string    裸金属服务器对应的主机ID
  server.addresses.{*}.[N].version
    string    IP地址版本。4：代表IPv4。6：代表IPv6。
  server.addresses.{*}.[N].addr
    string    IP地址
  server.addresses.{*}.[N].OS-EXT-IPS:type
    string    IP地址类型。fixed：代表私有IP地址。floating：代表浮动IP地址。
  server.addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC地址。
  server.addresses.{*}.[N].OS-EXT-IPS:port_id
    string    IP地址对应的端口ID
  server.key_name
    string    裸金属服务器使用的密钥对名称
  server.image.id
    string    镜像ID，格式为UUID。
  server.flavor.id
    string    裸金属服务器规格ID
  server.flavor.name
    string    裸金属服务器规格名称
  server.flavor.disk
    string    该裸金属服务器规格对应要求系统盘大小，0为不限制。
  server.flavor.vcpus
    string    该裸金属服务器规格对应的CPU核数
  server.flavor.ram
    string    该裸金属服务器规格对应的内存大小，单位为MB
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
  server.security_groups.[N].name
    string    安全组名称或者UUID
  server.security_groups.[N].id
    string    安全组ID。
  server.accessIPv4
    string    预留属性
  server.accessIPv6
    string    预留属性
  server.status
    string    裸金属服务器当前状态信息。
    
    取值范围：
    
    ACTIVE：运行中/正在关机/删除中
    BUILD：创建中
    ERROR：故障
    HARD_REBOOT：强制重启中
    REBOOT：重启中
    DELETED：实例已被正常删除
    SHUTOFF：关机/正在开机/删除中/重建中/重装操作系统中/重装操作系统失败/冻结
  server.progress
    integer    预留属性
  server.config_drive
    string    是否为裸金属服务器配置config drive分区。取值为：True或空字符串
  server.metadata.EcmResStatus
    string    裸机的冻结状态
  server.metadata.chargingMode
    string    裸金属服务器的计费类型。1：按包年包月计费（即prePaid：预付费方式）。
  server.metadata.metering.order_id
    string    按“包年/包月”计费的裸金属服务器对应的订单ID。
  server.metadata.metering.product_id
    string    按“包年/包月”计费的裸金属服务器对应的产品ID
  server.metadata.vpc_id
    string    裸金属服务器所属的虚拟私有云ID
  server.metadata.metering.image_id
    string    裸金属服务器操作系统对应的镜像ID
  server.metadata.metering.imagetype
    string    镜像类型，目前支持：公共镜像（gold）私有镜像（private）共享镜像（shared）
  server.metadata.baremetalPortIDList
    string    裸金属服务器的网卡列表。
  server.metadata.metering.resourcespeccode
    string    裸金属服务器对应的资源规格编码，格式为：{规格ID}.{os_type}，例如physical.o2.medium.linux。
  server.metadata.metering.resourcetype
    string    裸金属服务器对应的资源类型，取值为：hws.resource.type.pm
  server.metadata.image_name
    string    裸金属服务器操作系统对应的镜像名称
  server.metadata.op_svc_userid
    string    用户ID（登录管理控制台，进入我的凭证，即可看到“用户ID”）
  server.metadata.os_type
    string    操作系统类型，取值为：Linux、Windows
  server.metadata.__bms_support_evs
    string    裸金属服务器是否支持EVS卷。
  server.metadata.os_bit
    string    操作系统位数，一般取值为“32”或者“64”。
  server.OS-EXT-STS:task_state
    string    扩展属性，裸金属服务器当前的任务状态。例如：rebooting：重启中reboot_started：普通重启reboot_started_hard：强制重启powering-off：关机中powering-on：开机中rebuilding：重建中scheduling：调度中deleting：删除中
  server.OS-EXT-STS:vm_state
    string    扩展属性，裸金属服务器的稳定状态。例如：active：运行中shutoff：关机reboot：重启
  server.OS-EXT-SRV-ATTR:host
    string    扩展属性，裸金属服务器宿主名称
  server.OS-EXT-SRV-ATTR:instance_name
    string    扩展属性，裸金属服务器实例ID
  server.OS-EXT-STS:power_state
    integer    扩展属性，裸金属服务器电源状态。例如：0表示“NO STATE”1表示“RUNNING”4表示“SHUTDOWN”
  server.OS-EXT-SRV-ATTR:hypervisor_hostname
    string    扩展属性，裸金属服务器所在虚拟化主机名。
  server.OS-EXT-AZ:availability_zone
    string    扩展属性，裸金属服务器所在可用分区名称。
  server.OS-DCF:diskConfig
    string    扩展属性，磁盘配置，取值为以下两种：MANUAL：API使用镜像中的分区方案和文件系统创建裸金属服务器。如果目标flavor磁盘较大，则API不会对剩余磁盘空间进行分区。AUTO：API使用与目标flavor磁盘大小相同的单个分区创建裸金属服务器，API会自动调整文件系统以适应整个分区。
  server.fault.message
    string    故障信息
  server.fault.code
    integer    故障code
  server.fault.details
    string    故障详情
  server.fault.created
    string    故障时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T03:30:52Z
  server.OS-SRV-USG:launched_at
    string    裸金属服务器启动时间。时间戳格式为ISO 8601，例如：2019-05-22T03:23:59.000000
  server.OS-SRV-USG:terminated_at
    string    裸金属服务器删除时间。时间戳格式为ISO 8601，例如：2019-05-22T04:23:59.000000
  server.os-extended-volumes:volumes_attached.[N].id
    string    磁盘ID，格式为UUID
  server.os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    删裸金属服务器时是否一并删除该磁盘。true：是false：否
  server.os-extended-volumes:volumes_attached.[N].bootIndex
    string    启动标识，“0”代表启动盘，“-1“代表非启动盘
  server.os-extended-volumes:volumes_attached.[N].device
    string    磁盘设备名称，例如“/dev/sdb”。
  server.description
    string    裸金属服务器的描述信息
  server.host_status
    string    裸金属服务器宿主机状态。UP：服务正常UNKNOWN：状态未知DOWN：服务异常MAINTENANCE：维护状态空字符串：裸金属服务器无主机信息
  server.OS-EXT-SRV-ATTR:hostname
    string    裸金属服务器的主机名
  server.OS-EXT-SRV-ATTR:reservation_id
    string    批量创建场景，裸金属服务器的预留ID。当批量创建裸金属服务器时，这些服务器将拥有相同的reservation_id。您可以使用6.3.3-查询裸金属服务器详情列表API并指定reservation_id来过滤查询同一批创建的所有裸金属服务器。
  server.OS-EXT-SRV-ATTR:launch_index
    integer    批量创建场景，裸金属服务器的启动顺序
  server.OS-EXT-SRV-ATTR:kernel_id
    string    若使用AMI格式的镜像，则表示kernel image的UUID；否则，留空
  server.OS-EXT-SRV-ATTR:ramdisk_id
    string    若使用AMI格式镜像，则表示ramdisk image的UUID；否则，留空。
  server.OS-EXT-SRV-ATTR:root_device_name
    string    裸金属服务器系统盘的设备名称，例如“/dev/sda”。
  server.OS-EXT-SRV-ATTR:user_data
    string    创建裸金属服务器时指定的user_data，取值为base64编码后的结果或空字符串。
  server.locked
    boolean    裸金属服务器是否为锁定状态。true：锁定false：未锁定
  server.tags.[N]
    array<string>    裸金属服务器标签。
  server.os:scheduler_hints.dec_baremetal.[N]
    array<string>    是否在专属云中创建裸金属服务器，参数值为share或dedicate。约束：该值不传时默认为share。在专属云中创建裸金属服务器时，必须指定该字段为dedicate。
  server.enterprise_project_id
    string    裸金属服务器所属的企业项目ID
  server.sys_tags.[N].key
    string    键。最大长度36个unicode字符。key不能为空。不能包含非打印字符ASCII（0-31），以及特殊字符同一资源的key值不能重复。
  server.sys_tags.[N].value
    string    值。每个值最大长度43个unicode字符，可以为空字符串。不能包含非打印字符ASCII（0-31），以及特殊字符
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server": {
    "OS-DCF:diskConfig": "MANUAL",
    "OS-EXT-AZ:availability_zone": "az-dc-1",
    "OS-EXT-SRV-ATTR:host": "bms.dc1",
    "OS-EXT-SRV-ATTR:hostname": "bms-6e18",
    "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova002@2",
    "OS-EXT-SRV-ATTR:instance_name": "instance-00154f94",
    "OS-EXT-SRV-ATTR:kernel_id": "",
    "OS-EXT-SRV-ATTR:launch_index": 0,
    "OS-EXT-SRV-ATTR:ramdisk_id": "",
    "OS-EXT-SRV-ATTR:reservation_id": "r-08tuyo8v",
    "OS-EXT-SRV-ATTR:root_device_name": "/dev/sda",
    "OS-EXT-SRV-ATTR:user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiRtTGM1REEkN3IvWFVZaEI0VG1YZ0FCT1F2SE4wOHNoWTVZcDYzUXFDTTVyMHpmWjhJLkJlNW92UlU2QW85a25QNlZUVnhkckF5RTJtdC40S0NxcXBBNUVuUVppNC4nIHwgY2hwYXNzd2QgLWU7",
    "OS-EXT-STS:power_state": 1,
    "OS-EXT-STS:vm_state": "active",
    "OS-SRV-USG:launched_at": "2018-09-18T02:46:07.954587",
    "accessIPv4": "",
    "accessIPv6": "",
    "addresses": {
      "5849fdf1-9d79-4589-80c2-fe557990c417": [
        {
          "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:25:56:c3",
          "OS-EXT-IPS:port_id": "9e62503b-094e-4c6e-bc95-f10bbfb455d5",
          "OS-EXT-IPS:type": "fixed",
          "addr": "192.168.1.216",
          "version": "4"
        },
        {
          "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:25:56:c3",
          "OS-EXT-IPS:port_id": "9e62503b-094e-4c6e-bc95-f10bbfb455d5",
          "OS-EXT-IPS:type": "floating",
          "addr": "10.154.72.77",
          "version": "4"
        }
      ]
    },
    "config_drive": "",
    "created": "2018-09-18T02:43:26Z",
    "description": "bms-6e18",
    "enterprise_project_id": "2c7b6d77-9013-4d74-a221-2f612fc56372",
    "flavor": {
      "asic_accelerators": [],
      "disk": "9309",
      "gpus": [],
      "id": "physical.o2.medium",
      "name": "physical.o2.medium",
      "ram": "193047",
      "vcpus": "32"
    },
    "hostId": "cd243addb5d2c64e89218180b7a3ed95abe6882e81c337cc563137df",
    "host_status": "UP",
    "id": "53206ed0-56de-4d6b-b7ee-ffc62ca26f43",
    "image": {
      "id": "8589958c-6bc7-40c6-b81b-3fe4cd2e3d85"
    },
    "locked": false,
    "metadata": {
      "agency_name": "CES_test",
      "baremetalPortIDList": "[9e62503b-094e-4c6e-bc95-f10bbfb455d5]",
      "chargingMode": "1",
      "image_name": "redhat_7_2",
      "metering.image_id": "8589958c-6bc7-40c6-b81b-3fe4cd2e3d85",
      "metering.order_id": "CS1809181040HCFC2",
      "metering.product_id": "00301-74069-0--0",
      "metering.resourcespeccode": "physical.o2.medium.linux",
      "metering.resourcetype": "hws.resource.type.pm",
      "op_svc_userid": "745973c535ec4d4caba86f6f9419ff6d",
      "os_bit": "64",
      "os_type": "Linux",
      "regionId": "cn-north-1",
      "vpc_id": "5849fdf1-9d79-4589-80c2-fe557990c417"
    },
    "name": "bms-test1",
    "os:scheduler_hints": {},
    "progress": 0,
    "status": "ACTIVE",
    "sys_tags": [
      {
        "key": "_sys_enterprise_project_id",
        "value": "2c7b6d77-9013-4d74-a221-2f612fc56372"
      }
    ],
    "tags": [
      "__type_baremetal"
    ],
    "tenant_id": "bbf1946d374b44a0a2a95533562ba954",
    "updated": "2018-09-18T09:29:44Z",
    "user_id": "3fc5ab2b0c544979abcaafd86edd80e6"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
