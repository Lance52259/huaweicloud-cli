# ListBareMetalServers

用户根据设置的请求条件筛选裸金属服务器，并获取裸金属服务器的详细信息。该接口支持查询裸金属服务器计费方式，以及是否被冻结。

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/baremetalservers/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --detail
    optional    string    query    查询裸金属服务器结果的详细级别，级别越高，查询到的裸金属服务器信息越多，默认为4。可使用的级别为 1，2，3，4
  --enterprise_project_id
    optional    string    query    查询绑定某个企业项目的裸金属服务器
  --flavor
    optional    string    query    裸金属服务器规格ID
  --limit
    optional    integer    query    每页返回裸金属服务器的条数，默认值是25，最大值为1000。limit为每页返回裸金属服务器详情的条数
  --name
    optional    string    query    裸金属服务器名称
  --offset
    optional    integer    query    此接口为分页查询接口，offset为查询页码（起始页码为1），返回值包括总条数和裸金属服务器详情列表。传入offset：按limit值分页（limit默认为1000），返回第offset页裸金属服务器详情列表和总条数，总条数最大值为limit，不足按实际情况返回。不传入offset，传入limit：返回裸金属服务器详情列表和总条数，总条数最大值为limit，不足按实际情况返回。不传入offset，不传入limit：按25条分页，返回第1页裸金属服务器详情列表，总条数最大值为25，不足按实际情况返回。
  --reservation_id
    optional    string    query    批量创建裸金属服务器时，指定返回的ID，用于查询本次批量创建的裸金属服务器
  --status
    optional    string    query    裸金属服务器状态,只有管理员可以使用DELETED状态过滤查询已经删除的裸金属服务器。取值范围：ACTIVE、BUILD、ERROR、HARD_REBOOT、REBOOT、REBUILD、SHUTOFF
  --tags
    optional    string    query    裸金属服务器标签：__type_baremetal
```

## 请求示例

1. 执行 `hcloud BMS ListBareMetalServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BMS ListBareMetalServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "detail": "value",
    "enterprise_project_id": "value",
    "flavor": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "reservation_id": "value",
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud BMS ListBareMetalServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  servers.[N].id
    string    裸金属服务器ID，格式为UUID
  servers.[N].user_id
    string    创建裸金属服务器的用户ID，格式为UUID。
  servers.[N].name
    string    裸金属服务器名称
  servers.[N].created
    string    裸金属服务器创建时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T03:30:52Z
  servers.[N].updated
    string    裸金属服务器更新时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T04:30:52Z
  servers.[N].tenant_id
    string    裸金属服务器所属租户ID，格式为UUID。该参数和project_id表示相同的概念。
  servers.[N].hostId
    string    裸金属服务器对应的主机ID
  servers.[N].addresses.{*}.[N].version
    string    IP地址版本。4：代表IPv4。6：代表IPv6。
  servers.[N].addresses.{*}.[N].addr
    string    IP地址
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    IP地址类型。fixed：代表私有IP地址。floating：代表浮动IP地址。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC地址。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:port_id
    string    IP地址对应的端口ID
  servers.[N].key_name
    string    裸金属服务器使用的密钥对名称
  servers.[N].image.id
    string    镜像ID，格式为UUID。
  servers.[N].flavor.id
    string    裸金属服务器规格ID
  servers.[N].flavor.name
    string    裸金属服务器规格名称
  servers.[N].flavor.disk
    string    该裸金属服务器规格对应要求系统盘大小，0为不限制。
  servers.[N].flavor.vcpus
    string    该裸金属服务器规格对应的CPU核数
  servers.[N].flavor.ram
    string    该裸金属服务器规格对应的内存大小，单位为MB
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
  servers.[N].security_groups.[N].name
    string    安全组名称或者UUID
  servers.[N].security_groups.[N].id
    string    安全组ID。
  servers.[N].accessIPv4
    string    预留属性
  servers.[N].accessIPv6
    string    预留属性
  servers.[N].status
    string    裸金属服务器当前状态信息。
    
    取值范围：
    
    ACTIVE：运行中/正在关机/删除中
    BUILD：创建中
    ERROR：故障
    HARD_REBOOT：强制重启中
    REBOOT：重启中
    DELETED：实例已被正常删除
    SHUTOFF：关机/正在开机/删除中/重建中/重装操作系统中/重装操作系统失败/冻结
  servers.[N].progress
    integer    预留属性
  servers.[N].config_drive
    string    是否为裸金属服务器配置config drive分区。取值为：True或空字符串
  servers.[N].metadata.EcmResStatus
    string    裸机的冻结状态
  servers.[N].metadata.chargingMode
    string    裸金属服务器的计费类型。1：按包年包月计费（即prePaid：预付费方式）。
  servers.[N].metadata.metering.order_id
    string    按“包年/包月”计费的裸金属服务器对应的订单ID。
  servers.[N].metadata.metering.product_id
    string    按“包年/包月”计费的裸金属服务器对应的产品ID
  servers.[N].metadata.vpc_id
    string    裸金属服务器所属的虚拟私有云ID
  servers.[N].metadata.metering.image_id
    string    裸金属服务器操作系统对应的镜像ID
  servers.[N].metadata.metering.imagetype
    string    镜像类型，目前支持：公共镜像（gold）私有镜像（private）共享镜像（shared）
  servers.[N].metadata.baremetalPortIDList
    string    裸金属服务器的网卡列表。
  servers.[N].metadata.metering.resourcespeccode
    string    裸金属服务器对应的资源规格编码，格式为：{规格ID}.{os_type}，例如physical.o2.medium.linux。
  servers.[N].metadata.metering.resourcetype
    string    裸金属服务器对应的资源类型，取值为：hws.resource.type.pm
  servers.[N].metadata.image_name
    string    裸金属服务器操作系统对应的镜像名称
  servers.[N].metadata.op_svc_userid
    string    用户ID（登录管理控制台，进入我的凭证，即可看到“用户ID”）
  servers.[N].metadata.os_type
    string    操作系统类型，取值为：Linux、Windows
  servers.[N].metadata.__bms_support_evs
    string    裸金属服务器是否支持EVS卷。
  servers.[N].metadata.os_bit
    string    操作系统位数，一般取值为“32”或者“64”。
  servers.[N].OS-EXT-STS:task_state
    string    扩展属性，裸金属服务器当前的任务状态。例如：rebooting：重启中reboot_started：普通重启reboot_started_hard：强制重启powering-off：关机中powering-on：开机中rebuilding：重建中scheduling：调度中deleting：删除中
  servers.[N].OS-EXT-STS:vm_state
    string    扩展属性，裸金属服务器的稳定状态。例如：active：运行中shutoff：关机reboot：重启
  servers.[N].OS-EXT-SRV-ATTR:host
    string    扩展属性，裸金属服务器宿主名称
  servers.[N].OS-EXT-SRV-ATTR:instance_name
    string    扩展属性，裸金属服务器实例ID
  servers.[N].OS-EXT-STS:power_state
    integer    扩展属性，裸金属服务器电源状态。例如：0表示“NO STATE”1表示“RUNNING”4表示“SHUTDOWN”
  servers.[N].OS-EXT-SRV-ATTR:hypervisor_hostname
    string    扩展属性，裸金属服务器所在虚拟化主机名。
  servers.[N].OS-EXT-AZ:availability_zone
    string    扩展属性，裸金属服务器所在可用分区名称。
  servers.[N].OS-DCF:diskConfig
    string    扩展属性，磁盘配置，取值为以下两种：MANUAL：API使用镜像中的分区方案和文件系统创建裸金属服务器。如果目标flavor磁盘较大，则API不会对剩余磁盘空间进行分区。AUTO：API使用与目标flavor磁盘大小相同的单个分区创建裸金属服务器，API会自动调整文件系统以适应整个分区。
  servers.[N].fault.message
    string    故障信息
  servers.[N].fault.code
    integer    故障code
  servers.[N].fault.details
    string    故障详情
  servers.[N].fault.created
    string    故障时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T03:30:52Z
  servers.[N].OS-SRV-USG:launched_at
    string    裸金属服务器启动时间。时间戳格式为ISO 8601，例如：2019-05-22T03:23:59.000000
  servers.[N].OS-SRV-USG:terminated_at
    string    裸金属服务器删除时间。时间戳格式为ISO 8601，例如：2019-05-22T04:23:59.000000
  servers.[N].os-extended-volumes:volumes_attached.[N].id
    string    磁盘ID，格式为UUID
  servers.[N].os-extended-volumes:volumes_attached.[N].delete_on_termination
    string    删裸金属服务器时是否一并删除该磁盘。true：是false：否
  servers.[N].os-extended-volumes:volumes_attached.[N].bootIndex
    string    启动标识，“0”代表启动盘，“-1“代表非启动盘
  servers.[N].os-extended-volumes:volumes_attached.[N].device
    string    磁盘设备名称，例如“/dev/sdb”。
  servers.[N].description
    string    裸金属服务器的描述信息
  servers.[N].host_status
    string    裸金属服务器宿主机状态。UP：服务正常UNKNOWN：状态未知DOWN：服务异常MAINTENANCE：维护状态空字符串：裸金属服务器无主机信息
  servers.[N].OS-EXT-SRV-ATTR:hostname
    string    裸金属服务器的主机名
  servers.[N].OS-EXT-SRV-ATTR:reservation_id
    string    批量创建场景，裸金属服务器的预留ID。当批量创建裸金属服务器时，这些服务器将拥有相同的reservation_id。您可以使用6.3.3-查询裸金属服务器详情列表API并指定reservation_id来过滤查询同一批创建的所有裸金属服务器。
  servers.[N].OS-EXT-SRV-ATTR:launch_index
    integer    批量创建场景，裸金属服务器的启动顺序
  servers.[N].OS-EXT-SRV-ATTR:kernel_id
    string    若使用AMI格式的镜像，则表示kernel image的UUID；否则，留空
  servers.[N].OS-EXT-SRV-ATTR:ramdisk_id
    string    若使用AMI格式镜像，则表示ramdisk image的UUID；否则，留空。
  servers.[N].OS-EXT-SRV-ATTR:root_device_name
    string    裸金属服务器系统盘的设备名称，例如“/dev/sda”。
  servers.[N].OS-EXT-SRV-ATTR:user_data
    string    创建裸金属服务器时指定的user_data，取值为base64编码后的结果或空字符串。
  servers.[N].locked
    boolean    裸金属服务器是否为锁定状态。true：锁定false：未锁定
  servers.[N].tags.[N]
    array<string>    裸金属服务器标签。
  servers.[N].os:scheduler_hints.dec_baremetal.[N]
    array<string>    是否在专属云中创建裸金属服务器，参数值为share或dedicate。约束：该值不传时默认为share。在专属云中创建裸金属服务器时，必须指定该字段为dedicate。
  servers.[N].enterprise_project_id
    string    裸金属服务器所属的企业项目ID
  servers.[N].sys_tags.[N].key
    string    键。最大长度36个unicode字符。key不能为空。不能包含非打印字符ASCII（0-31），以及特殊字符同一资源的key值不能重复。
  servers.[N].sys_tags.[N].value
    string    值。每个值最大长度43个unicode字符，可以为空字符串。不能包含非打印字符ASCII（0-31），以及特殊字符
  count
    integer    裸金属服务器的列表总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "servers": [
    {
      "OS-DCF:diskConfig": "MANUAL",
      "OS-EXT-AZ:availability_zone": "kvmxen.dc1",
      "OS-EXT-SRV-ATTR:host": "bms.dc1",
      "OS-EXT-SRV-ATTR:hostname": "bms-test1",
      "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova002@2",
      "OS-EXT-SRV-ATTR:instance_name": "instance-0014bdc2",
      "OS-EXT-SRV-ATTR:kernel_id": "",
      "OS-EXT-SRV-ATTR:launch_index": 0,
      "OS-EXT-SRV-ATTR:ramdisk_id": "",
      "OS-EXT-SRV-ATTR:reservation_id": "r-qjad3fv0",
      "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
      "OS-EXT-STS:power_state": 1,
      "OS-EXT-STS:vm_state": "active",
      "OS-SRV-USG:launched_at": "2018-09-06T09:30:36.000000",
      "accessIPv4": "",
      "accessIPv6": "",
      "addresses": {
        "5849fdf1-9d79-4589-80c2-fe557990c417": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:3a:8d:f1",
            "OS-EXT-IPS:port_id": "c79d2813-94c9-4135-973e-cbf5d23e78e6",
            "OS-EXT-IPS:type": "fixed",
            "addr": "192.168.1.63",
            "version": "4"
          }
        ]
      },
      "config_drive": "",
      "created": "2018-09-06T09:29:27Z",
      "description": "bms-test1",
      "enterprise_project_id": "0",
      "flavor": {
        "asic_accelerators": [],
        "disk": "9309",
        "gpus": [],
        "id": "physical.s1.medium.ondemand",
        "name": "physical.s1.medium.ondemand",
        "ram": "193047",
        "vcpus": "32"
      },
      "hostId": "cd243addb5d2c64e89218180b7a3ed95abe6882e81c337cc563137df",
      "host_status": "UP",
      "id": "b544be62-1b3b-4982-ad98-572b002ac23b",
      "key_name": "KeyPair-dec-jx",
      "locked": false,
      "metadata": {
        "baremetalPortIDList": "[c79d2813-94c9-4135-973e-cbf5d23e78e6]",
        "chargingMode": 0
      },
      "name": "bms-test1",
      "os:scheduler_hints": {},
      "progress": 0,
      "status": "ACTIVE",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "0"
        }
      ],
      "tags": [
        "__type_baremetal"
      ],
      "tenant_id": "bbf1946d374b44a0a2a95533562ba954",
      "updated": "2018-09-10T01:20:58Z",
      "user_id": "0c50494c5816425eb05c40b5e81ab65a"
    },
    {
      "OS-DCF:diskConfig": "MANUAL",
      "OS-EXT-AZ:availability_zone": "kvmxen.dc1",
      "OS-EXT-SRV-ATTR:host": "bms.dc1",
      "OS-EXT-SRV-ATTR:hostname": "bms-test2",
      "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova002@2",
      "OS-EXT-SRV-ATTR:instance_name": "instance-0014581b",
      "OS-EXT-SRV-ATTR:kernel_id": "",
      "OS-EXT-SRV-ATTR:launch_index": 0,
      "OS-EXT-SRV-ATTR:ramdisk_id": "",
      "OS-EXT-SRV-ATTR:reservation_id": "r-i5w3yc9a",
      "OS-EXT-SRV-ATTR:root_device_name": "/dev/vda",
      "OS-EXT-STS:power_state": 4,
      "OS-EXT-STS:vm_state": "stopped",
      "OS-SRV-USG:launched_at": "2018-08-30T12:42:10.000000",
      "accessIPv4": "",
      "accessIPv6": "",
      "addresses": {
        "5849fdf1-9d79-4589-80c2-fe557990c417": [
          {
            "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:8f:38:2c",
            "OS-EXT-IPS:port_id": "460aa585-9f83-4719-9527-fc39ebaca9aa",
            "OS-EXT-IPS:type": "fixed",
            "addr": "192.168.1.50",
            "version": "4"
          }
        ]
      },
      "config_drive": "",
      "created": "2018-08-30T12:40:47Z",
      "description": "bms-test2",
      "enterprise_project_id": "0",
      "flavor": {
        "asic_accelerators": [],
        "disk": "9309",
        "gpus": [],
        "id": "physical.s1.medium",
        "name": "physical.s1.medium",
        "ram": "193047",
        "vcpus": "32"
      },
      "hostId": "cd243addb5d2c64e89218180b7a3ed95abe6882e81c337cc563137df",
      "host_status": "UP",
      "id": "a1541cfc-8ac3-43e9-a70d-b8d4b395b256",
      "key_name": "KeyPair-hec-tzy",
      "locked": false,
      "metadata": {
        "baremetalPortIDList": "[460aa585-9f83-4719-9527-fc39ebaca9aa]",
        "chargingMode": 1,
        "metering.order_id": "CS18083020422CNV9",
        "metering.product_id": "00301-167001-0--0"
      },
      "name": "bms-test2",
      "os:scheduler_hints": {},
      "status": "SHUTOFF",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "0"
        }
      ],
      "tags": [
        "__type_baremetal",
        "_sys_enterprise_project_id=9dd1131d-71fd-40fe-8f14-3fe6b6b5ef8b",
        "key1=value1",
        "three=3",
        "two=2"
      ],
      "tenant_id": "bbf1946d374b44a0a2a95533562ba954",
      "updated": "2018-09-06T10:00:25Z",
      "user_id": "3fc5ab2b0c544979abcaafd86edd80e6"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
