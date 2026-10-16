# ListImages

根据不同条件查询镜像列表信息。
可以在URI后面用‘?’和‘&’添加不同的查询条件组合，请参考请求样例。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`GET /v2/cloudimages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Sdk-Date
    optional    string    header    请求的发生时间,格式为YYYYMMDDTHHMMSSZ。取值为当前系统的GMT时间。使用AK/SK认证时该字段必选
  --__imagetype
    optional    string    query    镜像类型，目前支持以下类型：
    公共镜像：gold
    私有镜像：private
    共享镜像：shared
    市场镜像：market
  --__isregistered
    optional    string    query    镜像是否可用，取值为true，扩展接口会默认为true，普通用户只能查询取值为true的镜像。
  --__os_bit
    optional    string    query    操作系统位数，一般取值为32或者64。
  --__os_type
    optional    string    query    镜像系统类型，取值为Linux，Windows，Other。
  --__platform
    optional    string    query    镜像平台分类
  --__support_diskintensive
    optional    string    query    表示该镜像支持密集存储。如果镜像支持密集存储性能，则值为true，否则无需增加该属性。
  --__support_highperformance
    optional    string    query    表示该镜像支持高计算性能。如果镜像支持高计算性能，则值为true，否则无需增加该属性。
  --__support_kvm
    optional    string    query    如果镜像支持KVM，取值为true，否则无需增加该属性。
  --__support_kvm_gpu_type
    optional    string    query    表示该镜像是支持KVM虚拟化平台下的GPU类型，如果不支持KVM虚拟机下GPU类型，无需添加该属性。该属性与“__support_xen”和“__support_kvm”属性不共存。
  --__support_kvm_infiniband
    optional    string    query    如果镜像支持KVM虚拟化下Infiniband网卡类型，取值为true。否则，无需添加该属性。该属性与“__support_xen”属性不共存。
  --__support_largememory
    optional    string    query    表示该镜像支持超大内存。如果镜像支持超大内存，取值为true，否则无需增加该属性。
  --__support_xen
    optional    string    query    如果镜像支持XEN，取值为true，否则无需增加该属性。
  --__support_xen_gpu_type
    optional    string    query    表示该镜像是支持XEN虚拟化平台下的GPU优化类型，如果不支持XEN虚拟化下GPU类型，无需添加该属性 。该属性与“__support_xen”和“__support_kvm”属性不共存。
  --__support_xen_hana
    optional    string    query    如果镜像支持XEN虚拟化下HANA类型，取值为true。否则，无需添加该属性。该属性与“__support_xen”和“__support_kvm”属性不共存。
  --architecture
    optional    string    query    镜像架构类型。取值包括：
    x86
    arm
  --container_format
    optional    string    query    容器类型
  --created_at
    optional    string    query    镜像创建时间。支持按照时间点过滤查询，取值格式为“操作符:UTC时间”。
    其中操作符支持如下几种：
    gt：大于
    gte：大于等于
    lt：小于
    lte：小于等于
    eq：等于
    neq：不等于
    时间格式支持：yyyy-MM-ddThh:mm:ssZ或者yyyy-MM-dd hh:mm:ss
    例如，查询创建时间在2018-10-28 10:00:00之前的镜像，可以通过如下条件过滤：
    created_at=gt:2018-10-28T10:00:00Z
  --disk_format
    optional    string    query    镜像格式，目前支持vhd，zvhd、raw，qcow2,zvhd2。默认值是vhd。
  --enterprise_project_id
    optional    string    query    表示查询某个企业项目下的镜像。
    取值为0，表示查询属于default企业项目下的镜像。
    取值为UUID，表示查询属于该UUID对应的企业项目下的镜像。取值为all_granted_eps，表示查询当前用户所有企业项目下的镜像。
    关于企业项目ID的获取及企业项目特性的详细信息，请参考《企业管理用户指南》。
  --flavor_id
    optional    string    query    用于通过云服务器规格过滤出可用公共镜像，取值为规格ID。
    当前仅支持通过单个规格进行过滤。
  --id
    optional    string    query    镜像ID
  --limit
    optional    integer    query    用于分页，表示查询几条镜像记录，取值为整数，默认取值为500。
  --marker
    optional    string    query    用于分页，表示从哪个镜像开始查询，取值为镜像ID。
  --member_status
    optional    string    query    成员状态。目前取值有accepted、rejected、pending。accepted表示已经接受共享的镜像，rejected表示已经拒绝了其他用户共享的镜像，pending表示需要确认的其他用户的共享镜像。需要在查询时设置“visibility”参数为“shared”。
  --min_disk
    optional    integer    query    镜像运行需要的最小磁盘，单位为GB 。取值为40～1024GB。
  --min_ram
    optional    integer    query    镜像运行需要的最小内存，单位为MB。参数取值依据弹性云服务器的规格限制，一般设置为0。
  --name
    optional    string    query    镜像名称
  --owner
    optional    string    query    镜像属于哪个租户
  --protected
    optional    boolean    query    镜像是否是受保护，取值为true/false，一般查询公共镜像时候取值为true，查询私有镜像可以不指定。
  --sort_dir
    optional    string    query    用于排序，表示升序还是降序，取值为asc和desc。与sort_key一起组合使用，默认为降序desc。
  --sort_key
    optional    string    query    用于排序，表示按照哪个字段排序。取值为镜像属性name，container_format，disk_format，status ，id，size字段，默认为创建时间。
  --status
    optional    string    query    镜像状态。取值如下：
    queued：表示镜像元数据已经创建成功，等待上传镜像文件。
    saving：表示镜像正在上传文件到后端存储。
    deleted：表示镜像已经删除。
    killed：表示镜像上传错误。
    active：表示镜像可以正常使用。
  --tag
    optional    string    query    标签，用户为镜像增加自定义标签后可以通过该参数过滤查询。
  --updated_at
    optional    string    query    镜像修改时间。支持按照时间点过滤查询，取值格式为“ 操作符:UTC时间”。
    其中操作符支持如下几种：
    gt：大于
    gte：大于等于
    lt：小于
    lte：小于等于
    eq：等于
    neq：不等于
    时间格式支持：yyyy-MM-ddThh:mm:ssZ或者yyyy-MM-dd hh:mm:ss
    例如，查询修改时间在2018-10-28 10:00:00之前的镜像，可以通过如下条件过滤：
    updated_at=gt:2018-10-28T10:00:00Z
  --virtual_env_type
    optional    string    query    镜像使用环境类型：FusionCompute，Ironic，DataImage。如果弹性云服务器镜像，则取值为FusionCompute，如果是数据卷镜像则取值是DataImage，如果是裸金属服务器镜像，则取值是Ironic。
  --visibility
    optional    string    query    是否被其他租户可见，取值为public、private或shared
```

## 请求示例

1. 执行 `hcloud IMS ListImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS ListImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "__imagetype": "value",
    "__isregistered": "value",
    "__os_bit": "value",
    "__os_type": "value",
    "__platform": "value",
    "__support_diskintensive": "value",
    "__support_highperformance": "value",
    "__support_kvm": "value",
    "__support_kvm_gpu_type": "value",
    "__support_kvm_infiniband": "value",
    "__support_largememory": "value",
    "__support_xen": "value",
    "__support_xen_gpu_type": "value",
    "__support_xen_hana": "value",
    "architecture": "value",
    "container_format": "value",
    "created_at": "value",
    "disk_format": "value",
    "enterprise_project_id": "value",
    "flavor_id": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "member_status": "value",
    "min_disk": 1,
    "min_ram": 1,
    "name": "value",
    "owner": "value",
    "protected": true,
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "tag": "value",
    "updated_at": "value",
    "virtual_env_type": "value",
    "visibility": "value"
  }
}
```

```bash
hcloud IMS ListImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  images.[N].__backup_id
    string    备份ID。如果是备份创建的镜像，则填写为备份的ID，否则为空
  images.[N].__data_origin
    string    镜像来源。公共镜像为空
  images.[N].__description
    string    镜像描述信息。
    支持字母、数字、中文等，不支持回车、<、 >，长度不能超过1024个字符。
  images.[N].__image_size
    string    镜像文件的大小，单位为字节
  images.[N].__image_source_type
    string    镜像后端存储类型，目前只支持uds
  images.[N].__imagetype
    string    镜像类型，目前支持以下类型：
    公共镜像：gold
    私有镜像：private
    共享镜像：shared
    市场镜像：market
  images.[N].__isregistered
    string    是否是注册过的镜像，取值为“true”或者“false”
  images.[N].__originalimagename
    string    父镜像ID。公共镜像或通过文件创建的私有镜像，取值为空
  images.[N].__os_bit
    string    操作系统位数，一般取值为“32”或者“64”
  images.[N].__os_type
    string    操作系统类型，目前取值Linux， Windows，Other
  images.[N].__os_version
    string    操作系统具体版本
  images.[N].__platform
    string    镜像平台分类
  images.[N].__productcode
    string    市场镜像的产品ID
  images.[N].__support_diskintensive
    string    镜像来源表示该镜像支持密集存储。如果镜像支持密集存储性能，则值为true，否则无需增加该属性。
  images.[N].__support_highperformance
    string    表示该镜像支持高计算性能。如果镜像支持高计算性能，则值为true，否则无需增加该属性。
  images.[N].__support_kvm
    string    如果镜像支持KVM，取值为true，否则无需增加该属性。
  images.[N].__support_kvm_gpu_type
    string    表示该镜像是支持KVM虚拟化平台下的GPU类型，如果不支持KVM虚拟机下GPU类型，无需添加该属性。该属性与“__support_xen”和“__support_kvm”属性不共存。
  images.[N].__support_kvm_infiniband
    string    如果镜像支持KVM虚拟化下Infiniband网卡类型，取值为true。否则，无需添加该属性。该属性与“__support_xen”属性不共存。
  images.[N].__support_largememory
    string    表示该镜像支持超大内存。如果镜像支持超大内存，取值为true，否则无需增加该属性。
  images.[N].__support_xen
    string    如果镜像支持XEN，取值为true，否则无需增加该属性。
  images.[N].__support_xen_gpu_type
    string    表示该镜像是支持XEN虚拟化平台下的GPU优化类型，如果不支持XEN虚拟化下GPU类型，无需添加该属性            。该属性与“__support_xen”和“__support_kvm”属性不共存。
  images.[N].__support_xen_hana
    string    如果镜像支持XEN虚拟化下HANA类型，取值为true。否则，无需添加该属性。该属性与“__support_xen”             和“__support_kvm”属性不共存。
  images.[N].__system_support_market
    boolean    表示当前镜像是否支持发布为市场镜像,true表示支持,false 表示不支持
  images.[N].checksum
    string    目前暂时不使用
  images.[N].container_format
    string    容器类型
  images.[N].created_at
    string    创建时间。格式为UTC时间
  images.[N].disk_format
    string    镜像的格式，目前支持vhd，zvhd、raw，qcow2。默认值是vhd
  images.[N].enterprise_project_id
    string    表示当前镜像所属的企业项目。取值为0或无该值，表示属于default企业项目，取值为UUID，表示属于该UUID对应的企业项目。
  images.[N].file
    string    镜像文件下载和上传链接
  images.[N].id
    string    镜像ID
  images.[N].min_disk
    integer    镜像运行需要的最小磁盘容量，单位为GB。取值为40～1024GB。
  images.[N].min_ram
    integer    镜像运行需要的最小内存，单位为MB。参数取值依据弹性云服务器的规格限制，默认设置为0
  images.[N].name
    string    镜像名称。
    名称的首尾字母不能为空格。
    名称的长度至为1～128位。
    名称包含以下4种字符：
    大写字母
    小写字母
    数字
    特殊字符包含-、.、_、空格和中文。
  images.[N].owner
    string    镜像属于哪个租户
  images.[N].protected
    boolean    是否是受保护的，受保护的镜像不允许删除。取值为true或false
  images.[N].schema
    string    镜像视图
  images.[N].self
    string    镜像链接信息
  images.[N].size
    integer    目前暂时不使用
  images.[N].status
    string    镜像状态。取值如下：queued：表示镜像元数据已经创建成功，等待 上传镜像文件。saving：表示镜像 正在上传文件到后端存储。deleted：表示镜像已经删除。killed：表示镜像上传错误。active：表示镜像可以正常使用
  images.[N].tags.[N]
    array<string>    镜像标签列表
  images.[N].updated_at
    string    更新时间。格式为UTC时间
  images.[N].virtual_env_type
    string    镜像使用环境类型：FusionCompute，Ironic，DataImage。如果弹性云服务器镜像，则取值为FusionCompute，如果是数据卷镜像则取Dat            aImage，如果是裸金属服务器镜像，则取值是Ironic
  images.[N].virtual_size
    integer    目前暂时不使用
  images.[N].visibility
    string    是否被其他租户可见，取值为private、public或shared
  images.[N].__support_fc_inject
    string    表示当前镜像支持CloudInit密码/密钥注入方式，建议设置为"true"或者"false"。
    如果取值为"true"，表示该镜像不支持CloudInit注入密码/密钥，其他取值时表示支持CloudInit注入密钥/密码。
  images.[N].hw_firmware_type
    string    云服务器的启动方式。目前支持：
    bios：表示bios引导启动。
    uefi：表示uefi引导启动。
  images.[N].__support_arm
    string    是否是ARM架构类型的镜像，取值为“true”或者“false”。
  images.[N].max_ram
    string    镜像支持的最大内存，单位为MB。取值可以参考云服务器规格限制，一般不设置。
  images.[N].__system__cmkid
    string    加密镜像所使用的密钥ID。
  images.[N].__os_feature_list
    string    镜像附加属性。该属性采用JSON格式来标识镜像支持的高级特性清单。
  images.[N].__account_code
    string    收费镜像标识。
  images.[N].hw_vif_multiqueue_enabled
    string    镜像是否支持网卡多队列。取值为“true”或者“false”。
  images.[N].__is_offshelved
    string    表示当前市场镜像是否下架。true：已下架 false：未下架
  images.[N].__lazyloading
    string    镜像是否支持延迟加载。取值为“True”或“False”。
  images.[N].__root_origin
    string    表示当前镜像来源是从外部导入。取值：file。
  images.[N].__sequence_num
    string    表示当前镜像对应云服务器的系统盘插槽位置。目前暂时不用
  images.[N].active_at
    string    镜像状态变为正常的时间。
  images.[N].__support_agent_list
    string    镜像是否支持企业主机安全或主机监控。
    hss：企业主机安全
    ces：主机监控
  images.[N].__image_displayname
    string    对外展示名称。
  images.[N].__support_amd
    string    是否是AMD架构类型的镜像。取值为“true”或者“false”。
  images.[N].__support_kvm_hi1822_hisriov
    string    如果镜像支持sriov直通，取值为true，否则无需增加该属性。
  images.[N].__support_kvm_hi1822_hivirtionet
    string    如果镜像支持Virtio-net直通规格，取值为true，否则无需增加该属性。
  images.[N].os_shutdown_timeout
    string    设置虚拟机的优雅关机超时时间，设置范围为60-300，默认为60（取值为整数，单位为秒）。
    云服务器在优雅关机超时后会触发强制关机，避免实例长时间处于关机状态中。
    当您的云服务器关机过程中由于特定软件的状态、保存等原因导致优雅关机时间过长，会触发超时强制关机。
    您可以通过设置镜像该字段，使得发放的云服务器优雅关机超时时间变长。
    该字段当前只影响弹性云服务器，不影响裸金属服务器。
  page_info.next_marker
    string    分页时，作为查询下一页的marker，取值为镜像ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "images": [
    {
      "__image_source_type": "uds",
      "__imagetype": "gold",
      "__isregistered": "true",
      "__lazyloading": "true",
      "__os_bit": "64",
      "__os_type": "Linux",
      "__os_version": "CentOS 7.3 64bit",
      "__platform": "CentOS",
      "__support_fc_inject": "true",
      "__support_kvm_fpga_type": "VU9P",
      "checksum": "d41d8cd98f00b204e9800998ecf8427e",
      "container_format": "bare",
      "created_at": "2018-09-06T14:03:27Z",
      "disk_format": "zvhd2",
      "file": "/v2/images/bc6bed6e-ba3a-4447-afcc-449174a3eb52/file",
      "id": "bc6bed6e-ba3a-4447-afcc-449174a3eb52",
      "min_disk": 100,
      "min_ram": 2048,
      "name": "CentOS 7.3 64bit vivado",
      "owner": "1bed856811654c1cb661a6ca845ebc77",
      "protected": true,
      "schema": "/v2/schemas/image",
      "self": "/v2/images/bc6bed6e-ba3a-4447-afcc-449174a3eb52",
      "size": 0,
      "status": "active",
      "tags": [],
      "updated_at": "2018-09-06T15:17:33Z",
      "virtual_env_type": "FusionCompute",
      "virtual_size": null,
      "visibility": "public"
    },
    {
      "__image_source_type": "uds",
      "__imagetype": "gold",
      "__isregistered": "true",
      "__lazyloading": "true",
      "__os_bit": "64",
      "__os_type": "Linux",
      "__os_version": "CentOS 7.3 64bit",
      "__platform": "CentOS",
      "__support_kvm_fpga_type": "VU9P_COMMON",
      "checksum": "d41d8cd98f00b204e9800998ecf8427e",
      "container_format": "bare",
      "created_at": "2018-09-06T14:03:05Z",
      "disk_format": "zvhd2",
      "file": "/v2/images/0328c25e-c840-4496-81ac-c4e01b214b1f/file",
      "id": "0328c25e-c840-4496-81ac-c4e01b214b1f",
      "min_disk": 100,
      "min_ram": 2048,
      "name": "CentOS 7.3 64bit with sdx",
      "owner": "1bed856811654c1cb661a6ca845ebc77",
      "protected": true,
      "schema": "/v2/schemas/image",
      "self": "/v2/images/0328c25e-c840-4496-81ac-c4e01b214b1f",
      "size": 0,
      "status": "active",
      "tags": [],
      "updated_at": "2018-09-25T14:27:40Z",
      "virtual_env_type": "FusionCompute",
      "virtual_size": null,
      "visibility": "public"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
