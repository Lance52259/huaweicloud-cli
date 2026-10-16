# NovaListServersDetails

查询云服务器详情信息列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/servers/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --changes-since
    optional    string    query    云服务器上次更新状态的时间戳信息。时间戳为UTC格式。
  --flavor
    optional    string    query    云服务器规格ID。
  --image
    optional    string    query    镜像ID
    
    在使用image作为条件过滤时，不能同时支持其他过滤条件和分页条件。如果同时指定image及其他条件，则以image条件为准；当条件不含image时，接口功能不受限制。
  --ip
    optional    string    query    IPv4地址过滤结果，匹配规则为模糊匹配。
  --limit
    optional    integer    query    查询返回云服务器数量限制。
  --marker
    optional    string    query    从marker指定的云服务器ID的下一条数据开始查询。
  --name
    optional    string    query    云服务器名称。
  --not-tags
    optional    string    query    查询tag字段中不包含该值的云服务器，值为标签的Key。
    
    > 说明：
    > 
    > 系统近期对标签功能进行了升级。如果之前添加的Tag为“Key.Value”的形式，则查询的时候需要使用“Key”来查询。
    > 
    > 例如：之前添加的tag为“a.b”,则升级后，查询时需使用“not-tags=a”。
  --reservation_id
    optional    string    query    批量创建弹性云服务器时，指定返回的ID，用于查询本次批量创建的弹性云服务器。
  --sort_key
    optional    string    query    查询结果按弹性云服务器属性排序，默认排序顺序为created_at逆序。
  --status
    optional    string    query    云服务器状态。
    
    取值范围： ACTIVE， BUILD，DELETED，ERROR，HARD_REBOOT，MIGRATING，REBOOT，RESIZE，REVERT_RESIZE，SHELVED，SHELVED_OFFLOADED，SHUTOFF，UNKNOWN，VERIFY_RESIZE
    
    直到2.37微版本，非上面范围的status字段将返回空列表，2.38之后的微版本，将返回400错误。
    
    云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)。
  --tags
    optional    string    query    查询tag字段中包含该值的云服务器。
```

## 请求示例

1. 执行 `hcloud ECS NovaListServersDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaListServersDetails --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "changes-since": "value",
    "flavor": "value",
    "image": "value",
    "ip": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "not-tags": "value",
    "reservation_id": "value",
    "sort_key": "value",
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud ECS NovaListServersDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  servers.[N].name
    string    云服务器名称。
  servers.[N].id
    string    云服务器唯一标识。
  servers.[N].status
    string    云服务器当前状态信息。
    
    取值范围： ACTIVE， BUILD，DELETED，ERROR，HARD_REBOOT，MIGRATING，REBOOT，RESIZE，REVERT_RESIZE，SHELVED，SHELVED_OFFLOADED，SHUTOFF，UNKNOWN，VERIFY_RESIZE
    
    云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)。
  servers.[N].created
    string    云服务器创建时间。 时间格式例如：2019-05-22T07:48:53Z
  servers.[N].updated
    string    云服务器上一次更新时间。时间格式例如：2019-05-22T07:48:53Z
  servers.[N].flavor.id
    string    云服务器类型ID。
    
    微版本2.47后不支持。
  servers.[N].flavor.links.[N].href
    string    相应资源的链接。
  servers.[N].flavor.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  servers.[N].flavor.vcpus
    integer    该云服务器规格对应的CPU核数。
    
    在微版本2.47后支持。
  servers.[N].flavor.ram
    integer    该云服务器规格对应的内存大小，单位为MB。
    
    在微版本2.47后支持。
  servers.[N].flavor.disk
    integer    该云服务器规格对应要求系统盘大小，0为不限制。
    
    在微版本2.47后支持。
  servers.[N].flavor.ephemeral
    integer    未使用。
    
    在微版本2.47后支持。
  servers.[N].flavor.swap
    integer    未使用。
    
    在微版本2.47后支持。
  servers.[N].flavor.original_name
    string    云服务器规格名称。
    
    在微版本2.47后支持。
  servers.[N].flavor.extra_specs.{*}
    string    flavor扩展字段。
    
    在微版本2.47后支持。
  servers.[N].image.id
    string    镜像ID。
  servers.[N].image.links.[N].href
    string    相应资源的链接。
  servers.[N].image.links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  servers.[N].tenant_id
    string    云服务器所属租户ID。即项目id，与project_id表示相同的概念。
  servers.[N].key_name
    string    SSH密钥名称。
  servers.[N].user_id
    string    云服务器所属用户ID。
  servers.[N].metadata.{*}
    string    云服务器元数据。
  servers.[N].hostId
    string    云服务器对应的主机ID。
  servers.[N].addresses.{*}.[N].addr
    string    IP地址。
  servers.[N].addresses.{*}.[N].version
    integer    IP地址类型，值为4或6。
    
    4：IP地址类型是IPv4
    6：IP地址类型是IPv6
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    扩展属性，MAC地址。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    扩展属性，分配IP地址方式。
  servers.[N].security_groups.[N].name
    string    安全组名称或者uuid。
  servers.[N].links.[N].href
    string    相应资源的链接。
  servers.[N].links.[N].rel
    string    有三种取值。self：自助链接包含版本链接的资源。立即链接后使用这些链接。bookmark：书签链接提供了一个永久资源的永久链接，该链接适合于长期存储。alternate：备用链接可以包含资源的替换表示形式。例如，OpenStack计算映像可能在OpenStack映像服务中有一个替代表示。
  servers.[N].OS-DCF:diskConfig
    string    扩展属性，磁盘配置方式。对镜像启动云服务器生效。
    
    取值范围：
    
    - AUTO: API使用单个分区构建目标磁盘大小的云服务器。 API会自动调整文件系统以适应整个分区。
    - MANUAL：API使用源映像中的分区方案和文件系统构建服务器。如果目标磁盘较大，则API不分区剩余的磁盘空间。
  servers.[N].OS-EXT-AZ:availability_zone
    string    扩展属性，可用分区编码。
  servers.[N].OS-EXT-SRV-ATTR:host
    string    扩展属性，与主机宿主名称。
  servers.[N].OS-EXT-SRV-ATTR:hypervisor_hostname
    string    扩展属性，hypervisor主机名。
  servers.[N].OS-EXT-SRV-ATTR:instance_name
    string    扩展属性，云服务器实例ID。
  servers.[N].OS-EXT-STS:power_state
    integer    扩展属性，云服务器电源状态。
    
    取值范围：0，1，2，3，4
    
    - 0 : pending
    - 1 : running
    - 2 : paused
    - 3 : shutdown
    - 4 : crashed
  servers.[N].OS-EXT-STS:task_state
    string    扩展属性，云服务器任务状态。
    
    取值范围：
    
    SHOUTOFF, RESIZE, REBUILD, VERIFY_RESIZE, REVERT_RESIZE, PAUSED, MIGRATING, SUSPENDED, RESCUE, ERROR, DELETED,SOFT_DELETED,SHELVED,SHELVED_OFFLOADED
    
    取值范围请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)表3。
  servers.[N].OS-EXT-STS:vm_state
    string    扩展属性，云服务器状态。
    
    取值范围：
    
    ACTIVE,BUILDING,STOPPED,RESIZED,PAUSED,SUSPENDED,RESCUED,ERROR,DELETED,SOFT_DELETED,SHELVED,SHELVED_OFFLOADED
    
    云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)。
  servers.[N].OS-SRV-USG:launched_at
    string    扩展属性，云服务器启动时间。时间格式例如：2019-05-22T07:48:19.000000
  servers.[N].OS-SRV-USG:terminated_at
    string    扩展属性，云服务器关闭时间。
    
    时间格式例如：2019-05-22T07:48:19.000000
  servers.[N].os-extended-volumes:volumes_attached.[N].id
    string    云磁盘ID。
  servers.[N].os-extended-volumes:volumes_attached.[N].delete_on_termination
    boolean    一个标志，指示在删除服务器时是否删除附加的卷。、
    
    默认情况下，这是False
    
    微版本2.3后支持
  servers.[N].fault.code
    integer    错误码。
  servers.[N].fault.created
    string    异常出现的时间。
  servers.[N].fault.message
    string    异常描述信息。
  servers.[N].fault.details
    string    异常详情信息。
  servers.[N].description
    string    弹性云服务器的描述信息。
    
    微版本2.19后支持
  servers.[N].host_status
    string    nova-compute状态。
    
    - UP：服务正常
    - UNKNOWN：状态未知
    - DOWN：服务异常
    - MAINTENANCE：维护状态
    - 空字符串：弹性云服务器无主机信息
  servers.[N].OS-EXT-SRV-ATTR:hostname
    string    弹性云服务器的主机名。
    
    微版本2.3后支持
  servers.[N].OS-EXT-SRV-ATTR:reservation_id
    string    批量创建场景，弹性云服务器的预留ID。
    
    微版本2.3后支持
  servers.[N].OS-EXT-SRV-ATTR:launch_index
    integer    批量创建场景，弹性云服务器的启动顺序。
    
    微版本2.3后支持
  servers.[N].OS-EXT-SRV-ATTR:kernel_id
    string    若使用AMI格式的镜像，则表示kernel image的UUID；否则，留空。
    
    微版本2.3后支持
  servers.[N].OS-EXT-SRV-ATTR:ramdisk_id
    string    若使用AMI格式镜像，则表示ramdisk image的UUID；否则，留空。
    
    微版本2.3后支持
  servers.[N].OS-EXT-SRV-ATTR:root_device_name
    string    弹性云服务器系统盘的设备名称。
    
    微版本2.3后支持
  servers.[N].OS-EXT-SRV-ATTR:user_data
    string    创建弹性云服务器时指定的user_data。
    
    微版本2.3后支持
  servers.[N].tags.[N]
    array<string>    云服务器的标签列表。
    
    系统近期对标签功能进行了升级，升级后，返回的tag值遵循如下规则：
    
    - key与value使用“=”连接，如“key=value”。
    - 如果value为空字符串，则仅返回key。
  servers.[N].locked
    boolean    当云服务器被锁时为True，否则为False。
    
    微版本2.9后支持
  servers.[N].accessIPv4
    string    预留属性。
  servers.[N].accessIPv6
    string    预留属性。
  servers.[N].config_drive
    string    预留属性。
  servers.[N].progress
    integer    预留属性
  servers.[N].os:scheduler_hints.tenancy.[N]
    array<string>    在指定的专属主机或者共享主机上创建弹性云服务器。
    参数值为shared或者dedicated。
  servers.[N].os:scheduler_hints.dedicated_host_id.[N]
    array<string>    专属主机ID。
    此属性仅在tenancy值为dedicated时有效。
  servers_links.[N].href
    string    相应资源的链接。
  servers_links.[N].rel
    string    对应快捷链接。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "servers": [
    {
      "addresses": {
        "68269e6e-4a27-441b-8029-35373ad50bd9": [
          {
            "addr": "192.168.0.3",
            "version": 4
          }
        ]
      },
      "created": "2012-09-07T16:56:37Z",
      "flavor": {
        "id": "1",
        "links": [
          {
            "href": "http://openstack.example.com/openstack/flavors/1",
            "rel": "bookmark"
          }
        ]
      },
      "hostId": "16d193736a5cfdb60c697ca27ad071d6126fa13baeb670fc9d10645e",
      "id": "05184ba3-00ba-4fbc-b7a2-03b62b884931",
      "image": "",
      "links": [
        {
          "href": "http://openstack.example.com/v2/openstack/servers/05184ba3-00ba-4fbc-b7a2-03b62b884931",
          "rel": "self"
        },
        {
          "href": "http://openstack.example.com/openstack/servers/05184ba3-00ba-4fbc-b7a2-03b62b884931",
          "rel": "bookmark"
        }
      ],
      "metadata": {},
      "name": "new-server-test",
      "progress": 0,
      "status": "ACTIVE",
      "tenant_id": "openstack",
      "updated": "2012-09-07T16:56:37Z",
      "user_id": "fake"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
