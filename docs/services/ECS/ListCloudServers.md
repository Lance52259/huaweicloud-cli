# ListCloudServers

查询云服务器列表接口。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1.1/{{project_id}}/cloudservers/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    云服务器所在的AZ，匹配规则为模糊匹配。
  --availability_zone_eq
    optional    string    query    云服务器所在的AZ，匹配规则为精确匹配。
  --charging_mode
    optional    string    query    云服务器的计费类型。
  --enterprise_project_id
    optional    string    query    过滤绑定某个企业项目的云服务器。
    若需要查询当前用户所有企业项目绑定的云服务，请传参all_granted_eps。
  --expect-fields
    optional    array<string>    query    控制查询输出的字段。在默认字段的基础上选择是否查询。
      launched_at：云服务器启动时间。
      key_name：云服务器使用的密钥对名称。
      locked：云服务器是否为锁定状态。
      root_device_name：云服务器系统盘的设备名称。
      tenancy：在专属主机或共享池中创建云服务器。
      dedicated_host_id：专属主机ID。
      enterprise_project_id：查询绑定某个企业项目的云服务器。
      tags：云服务器的标签列表。
      metadata：云服务器元数据。
      addresses：云服务器对应的网络地址信息。
      security_groups：云服务器的安全组信息。
      volumes_attached：云服务器挂载磁盘信息。
      image：云服务器镜像信息。
      power_state：云服务器电源状态。
      cpu_options：自定义CPU选项。
      market_info：云服务器计费信息，包含计费类型、到期时间等字段。
  --flavor_name
    optional    string    query    云服务器规格名称。
  --id
    optional    string    query    云服务器ID，格式为UUID，匹配规则为精确匹配。
  --image_id
    optional    string    query    镜像ID。
  --in_recycle_bin
    optional    boolean    query    云服务器是否处于回收站中
  --key_name
    optional    string    query    云服务器使用的密钥对名称。
  --launched_since
    optional    string    query    过滤在launched_since时间之后启动的云服务器。格式为ISO8601时间格式，例如：2013-06-09T06:42:18Z。
  --limit
    optional    integer    query    查询返回VM数量限制。
    limit 默认为10，最大为100。
  --marker
    optional    string    query    以单页最后一条server的ID作为分页标记。
  --metadata
    optional    string    query    元数据过滤，支持key=value过滤。
  --metadata-key
    optional    string    query    元数据key过滤。
  --name
    optional    string    query    云服务器名称，匹配规则为模糊匹配。
  --not-tags
    optional    string    query    查询tag字段中不包含该值的云服务器
  --spod_id
    optional    string    query    共池裸机按整机柜发放的同一批次的批创id。
  --status
    optional    string    query    云服务器状态。
    
    取值范围：
    
    ACTIVE， BUILD，ERROR，HARD_REBOOT，MIGRATING，REBOOT，RESIZE，REVERT_RESIZE，SHELVED，SHELVED_OFFLOADED，SHUTOFF，UNKNOWN，VERIFY_RESIZE
    
    弹性云服务器状态说明请参考[云服务器状态](https://support.huaweicloud.com/api-ecs/ecs_08_0002.html)
  --tags
    optional    string    query    查询tag字段中包含该值的云服务器。
```

## 请求示例

1. 执行 `hcloud ECS ListCloudServers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ListCloudServers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "availability_zone_eq": "value",
    "charging_mode": "value",
    "enterprise_project_id": "value",
    "expect-fields": [
      "value1"
    ],
    "flavor_name": "value",
    "id": "value",
    "image_id": "value",
    "in_recycle_bin": true,
    "key_name": "value",
    "launched_since": "value",
    "limit": 1,
    "marker": "value",
    "metadata": "value",
    "metadata-key": "value",
    "name": "value",
    "not-tags": "value",
    "spod_id": "value",
    "status": "value",
    "tags": "value"
  }
}
```

```bash
hcloud ECS ListCloudServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  servers.[N].id
    string    云服务器唯一标识。
  servers.[N].name
    string    云服务器名称。
  servers.[N].status
    string    云服务器当前状态信息。
  servers.[N].tenant_id
    string    云服务器所属租户ID。即项目id，与project_id表示相同的概念。
  servers.[N].user_id
    string    云服务器所属用户ID。
  servers.[N].market_info.charge_mode
    string    计费类型
  servers.[N].market_info.prepaid_info.expired_time
    string    -
  servers.[N].availability_zone
    string    可用分区
  servers.[N].vm_state
    string    云服务器的状态。
  servers.[N].task_state
    string    云服务器任务状态。
  servers.[N].power_state
    integer    云服务器电源状态。
  servers.[N].created
    string    云服务器创建时间。 时间格式例如：2020-05-22T07:48:53Z。
  servers.[N].in_recycle_bin
    boolean    云服务器是否处于回收站中
  servers.[N].spod_id
    string    共池裸机按整机柜发放的同一批次的批创ID
  servers.[N].updated
    string    云服务器上一次更新时间。时间格式例如：2020-05-22T07:48:53Z
  servers.[N].launched_at
    string    云服务器启动时间。时间格式例如：2020-05-22T07:48:53.000000。
  servers.[N].description
    string    云服务器的描述信息。
  servers.[N].key_name
    string    云服务器使用的密钥对名称。
  servers.[N].locked
    boolean    云服务器是否为锁定状态。
    
    true：锁定
    false：未锁定
  servers.[N].root_device_name
    string    云服务器系统盘的设备名称，例如当系统盘的磁盘模式是VDB时，为/dev/vda。
  servers.[N].tenancy
    string    在专属主机或共享池中创建云服务器。默认为在共享池创建。值为： shared或dedicated。
    
    shared：表示共享池。
    dedicated:表示专属主机。
  servers.[N].dedicated_host_id
    string    专属主机ID。此属性仅在tenancy值为dedicated时有效，不指定此属性，系统将自动分配租户可自动放置云服务器的专属主机。
  servers.[N].enterprise_project_id
    string    查询绑定某个企业项目的云服务器。
    若需要查询当前用户所有企业项目绑定的云服务，请传参all_granted_eps。
  servers.[N].metadata.{*}
    string    云服务器元数据。
  servers.[N].tags.[N]
    array<string>    云服务器的标签列表。
  servers.[N].addresses.{*}.[N].addr
    string    IP地址。
  servers.[N].addresses.{*}.[N].version
    integer    IP地址类型，值为4或6。
    
    4：IP地址类型是IPv4
    6：IP地址类型是IPv6
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:port_id
    string    IP地址对应的端口ID。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    扩展属性，MAC地址。
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    扩展属性，分配IP地址方式。
    
    fixed：代表私有IP地址。
    floating：代表浮动IP地址。
  servers.[N].addresses.{*}.[N].primary
    boolean    是否是主网卡。
    
    true：主网卡。
    false：辅助网卡。
  servers.[N].security_groups.[N].name
    string    安全组名称。
  servers.[N].security_groups.[N].id
    string    安全组ID。
  servers.[N].volumes_attached.[N].id
    string    云磁盘ID。
  servers.[N].volumes_attached.[N].delete_on_termination
    boolean    一个标志，指示在删除服务器时是否删除附加的卷。
    默认情况下，这是False
  servers.[N].volumes_attached.[N].device
    string    挂载点
  servers.[N].volumes_attached.[N].bootIndex
    string    盘在云服务器上的挂载顺序，0表示启动盘。
  servers.[N].volumes_attached.[N].size
    integer    云盘大小（单位：GB）。
  servers.[N].image.id
    string    镜像ID。
  servers.[N].flavor.id
    string    云服务器类型ID。
  servers.[N].flavor.name
    string    云服务器规格名称。
  servers.[N].flavor.vcpus
    integer    该云服务器规格对应的CPU核数。
  servers.[N].flavor.ram
    integer    该云服务器规格对应的内存大小，单位为MB.
  servers.[N].flavor.disk
    integer    该云服务器规格对应要求系统盘大小，0为不限制。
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
  servers.[N].fault.code
    integer    错误码。
  servers.[N].fault.created
    string    异常出现的时间。
  servers.[N].fault.message
    string    异常描述信息。
  servers.[N].fault.details
    string    异常详情信息。
  servers.[N].cpu_options.hw:cpu_threads
    integer    CPU超线程数， 决定CPU是否开启超线程。取值范围：1，2。
    
    - 1: 关闭超线程。
    - 2: 打开超线程。
    
    取值不能大于flavor中的   hw:cpu_threads，并且目标flavor配置需满足 "hw:cpu_policy": "dedicated","hw:cpu_threads": "2"需要同时满足如下条件，才能设置为“关闭超线程”
    
    - 只能在实例创建或者resize时指定。
    - 只有目标flavor的extra_specs参数：
    - 存在“hw:cpu_policy”并取值为“dedicated”。
    - 存在“hw:cpu_threads”并取值为“2”。
  servers_links.[N].href
    string    相应资源的链接。
  servers_links.[N].rel
    string    对应快捷链接。
  request_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
