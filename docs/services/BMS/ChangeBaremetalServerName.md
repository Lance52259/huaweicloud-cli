# ChangeBaremetalServerName

修改裸金属服务器名称

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/baremetalservers/{{server_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    裸金属服务器ID
  --server.name
    required    string    body    修改后的裸金属服务器名称
```

## 请求示例

```bash
hcloud BMS ChangeBaremetalServerName --cli-profile=profileName --project_id=value --server_id=value --server.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server.name
    string    裸金属服务器名称
  server.id
    string    裸金属服务器唯一标识ID
  server.status
    string    裸金属服务器当前状态。ACTIVE：运行中/正在关机/删除中BUILD：创建中ERROR：故障HARD_REBOOT：强制重启中REBOOT：重启中 SHUTOFF：关机/正在开机/删除中/重建中/重装操作系统中/重装操作系统失败/冻结
  server.created
    string    裸金属服务器创建时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T03:30:52Z
  server.updated
    string    裸金属服务器上一次更新时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T04:30:52Z
  server.flavor.id
    string    规格ID
  server.flavor.links.[N].rel
    string    快捷链接标记名称
  server.flavor.links.[N].href
    string    对应快捷链接
  server.image.id
    string    裸金属服务器镜像ID
  server.image.links.[N].rel
    string    快捷链接标记名称
  server.image.links.[N].href
    string    对应快捷链接
  server.tenant_id
    string    裸金属服务器所属租户ID，格式为UUID。该参数和project_id表示相同的概念。
  server.key_name
    string    SSH密钥名称
  server.user_id
    string    裸金属服务器所属用户ID。
  server.metadata.key
    string    metadata键、值。键、值长度均不大于255字节。
  server.hostId
    string    裸金属服务器的主机ID
  server.addresses.vpc_id.[N].version
    integer    IP地址版本。4：代表IPv4。6：代表IPv6。
  server.addresses.vpc_id.[N].addr
    string    IP地址
  server.addresses.vpc_id.[N].OS-EXT-IPS:type
    string    IP地址类型。fixed：代表私有IP地址。floating：代表浮动IP地址。
  server.addresses.vpc_id.[N].OS-EXT-IPS-MAC:mac_addr
    string    MAC地址
  server.addresses.vpc_id.[N].OS-EXT-IPS:port_id
    string    IP地址对应的端口ID
  server.security_groups.[N].name
    string    创建裸金属服务器时未指定安全组，该值为default。创建裸金属服务器时，需要指定已有安全组的ID（UUID格式）。
  server.links.[N].rel
    string    快捷链接标记名称
  server.links.[N].href
    string    对应快捷链接
  server.OS-DCF:diskConfig
    string    扩展属性，磁盘配置方式，取值为如下两种：MANUAL：API使用镜像中的分区方案和文件系统创建裸金属服务器。如果目标flavor磁盘较大，则API不会对剩余磁盘空间进行分区。AUTO：API使用与目标flavor磁盘大小相同的单个分区创建裸金属服务器，API会自动调整文件系统以适应整个分区。
  server.OS-EXT-AZ:availability_zone
    string    扩展属性，可用分区编码。
  server.OS-EXT-SRV-ATTR:host
    string    扩展属性，裸金属服务器宿主名称
  server.OS-EXT-SRV-ATTR:hypervisor_hostname
    string    扩展属性，hypervisor主机名称，由Nova virt驱动提供
  server.OS-EXT-SRV-ATTR:instance_name
    string    扩展属性，裸金属服务器实例ID
  server.OS-EXT-STS:power_state
    integer    扩展属性，裸金属服务器电源状态。例如：0表示“NO STATE”1表示“RUNNING”4表示“SHUTDOWN”
  server.OS-EXT-STS:task_state
    string    扩展属性，裸金属服务器任务状态。例如：rebooting表示重启中reboot_started表示普通重启reboot_started_hard表示强制重启powering-off表示关机中powering-on表示开机中rebuilding表示重建中scheduling表示调度中deleting表示删除中
  server.OS-EXT-STS:vm_state
    string    扩展属性，裸金属服务器状态。例如：RUNNING表示运行中SHUTOFF表示关机REBOOT表示重启
  server.OS-SRV-USG:launched_at
    string    扩展属性，裸金属服务器启动时间。时间戳格式为ISO 8601，例如：2019-05-25T03:40:25.000000
  server.OS-SRV-USG:terminated_at
    string    扩展属性，裸金属服务器关闭时间。时间戳格式为ISO 8601，例如：2019-06-25T03:40:25.000000
  server.os-extended-volumes:volumes_attached.[N].id
    string    云硬盘ID
  server.os-extended-volumes:volumes_attached.[N].delete_on_termination
    boolean    删裸金属服务器时是否一并删除该卷。true：是false：否
  server.accessIPv4
    string    预留属性
  server.accessIPv6
    string    预留属性
  server.fault.message
    string    故障信息
  server.fault.code
    integer    故障code
  server.fault.details
    string    故障详情
  server.fault.created
    string    故障时间。时间戳格式为ISO 8601：YYYY-MM-DDTHH:MM:SSZ，例如：2019-05-22T03:30:52Z
  server.config_drive
    string    config drive信息
  server.progress
    integer    预留属性
  server.description
    string    裸金属服务器的描述信息。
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
    string    裸金属服务器系统盘的设备名称，例如“/dev/sdb”。
  server.OS-EXT-SRV-ATTR:user_data
    string    创建裸金属服务器时指定的user_data。取值为base64编码后的结果或空字符串。
  server.locked
    boolean    裸金属服务器实例是否为锁定状态。true：锁定false：未锁定
  server.tags.[N]
    array<string>    裸金属服务器标签
  server.sys_tags.[N].key
    string    键。最大长度36个unicode字符。key不能为空。不能包含非打印字符ASCII（0-31），以及特殊字符同一资源的key值不能重复。
  server.sys_tags.[N].value
    string    值。每个值最大长度43个unicode字符，可以为空字符串。不能包含非打印字符ASCII（0-31），以及特殊字符
  server.enterprise_project_id
    string    enterprise_project_id。
  server.os:scheduler_hints.group.[N]
    array<string>    反亲和性组信息。
    
    UUID格式。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "OS-DCF:diskConfig": "MANUAL",
  "OS-EXT-AZ:availability_zone": "az-dc-1",
  "OS-EXT-SRV-ATTR:host": "bms.az-dc-1",
  "OS-EXT-SRV-ATTR:hypervisor_hostname": "nova004@2",
  "OS-EXT-SRV-ATTR:instance_name": "instance-0000ebd3",
  "OS-EXT-STS:power_state": 1,
  "OS-EXT-STS:task_state": null,
  "OS-EXT-STS:vm_state": "active",
  "OS-SRV-USG:launched_at": "2017-05-25T03:40:25.066078",
  "OS-SRV-USG:terminated_at": null,
  "accessIPv4": "",
  "accessIPv6": "",
  "addresses": {
    "08a7715f-7de6-4ff9-a343-95ba4209f24a": [
      {
        "OS-EXT-IPS-MAC:mac_addr": "fa:16:3e:0e:c4:77",
        "OS-EXT-IPS:type": "fixed",
        "addr": "192.168.0.107",
        "version": "4"
      }
    ]
  },
  "config_drive": "",
  "created": "2017-05-24T06:14:05Z",
  "flavor": {
    "id": "physical.83.medium",
    "links": [
      {
        "href": "https://bms.az0.dc1.domainname.com/c685484a8cc2416b97260938705deb65/flavors/physical.83.medium",
        "rel": "bookmark"
      }
    ]
  },
  "hostId": "e9c3ee0fcc58ab6085cf30df70b5544eab958858fb50d925f023e53e",
  "id": "95bf2490-5428-432c-ad9b-5e3406f869dd",
  "image": {
    "id": "1a6635d8-afea-4f2b-abb6-27a202bad319",
    "links": [
      {
        "href": "https://bms.az0.dc1.domainname.com/c685484a8cc2416b97260938705deb65/images/1a6635d8-afea-4f2b-abb6-27a202bad319",
        "rel": "bookmark"
      }
    ]
  },
  "key_name": "KeyPair-JX",
  "links": [
    {
      "href": "https://bms.az0.dc1.domainname.com/v2.1/c685484a8cc2416b97260938705deb65/servers/95bf2490-5428-432c-ad9b-5e3406f869dd",
      "rel": "self"
    },
    {
      "href": "https://bms.az0.dc1.domainname.com/c685484a8cc2416b97260938705deb65/servers/95bf2490-5428-432c-ad9b-5e3406f869dd",
      "rel": "bookmark"
    }
  ],
  "metadata": {
    "op_svc_userid": "1311c433dd9b408886f57d695c229cbe"
  },
  "name": "bms-83",
  "os-extended-volumes:volumes_attached": [
    {
      "id": "dfa375b5-9856-44ad-a937-a4802b6434c3"
    },
    {
      "id": "bb9f1b27-843b-4561-b62e-ca18eeaec417"
    },
    {
      "id": "86e801c3-acc6-465d-890c-d43ba493f553"
    },
    {
      "id": "0994d3ac-3c6a-495c-a439-c597a4f08fa6"
    }
  ],
  "progress": 0,
  "security_groups": [
    {
      "name": "0011b620-4982-42e4-ad12-47c95ca495c4"
    }
  ],
  "status": "ACTIVE",
  "tenant_id": "c685484a8cc2416b97260938705deb65",
  "updated": "2017-05-25T03:40:25Z",
  "user_id": "1311c433dd9b408886f57d695c229cbe"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
