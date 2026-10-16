# UpdateImage

更新镜像信息接口，主要用于镜像属性的修改。当前仅支持可用（active）状态的镜像更新相关信息。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`PATCH /v2/cloudimages/{{image_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --image_id
    required    string    path    镜像ID
  --[N].op
    optional    string    body    操作类型，目前取值为add，replace和remove。
  --[N].path
    optional    string    body    需要更新的属性名称，需要在属性名称前加“/”。
  --[N].value
    optional    string    body    需要更新属性的值。
```

## 请求示例

1. 执行 `hcloud IMS UpdateImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS UpdateImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "op": "value",
    "path": "value",
    "value": "value"
  },
  "path": {
    "image_id": "value"
  }
}
```

```bash
hcloud IMS UpdateImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  __backup_id
    string    备份ID。如果是备份创建的镜像，则填写为备份的ID，否则为空
  __data_origin
    string    镜像来源。公共镜像为空
  __description
    string    镜像描述信息。
    支持字母、数字、中文等，不支持回车、<、 >，长度不能超过1024个字符。
  __image_size
    string    镜像文件的大小，单位为字节
  __image_source_type
    string    镜像后端存储类型，目前只支持uds
  __imagetype
    string    镜像类型，目前支持以下类型：
    公共镜像：gold
    私有镜像：private
    共享镜像：shared
    市场镜像：market
  __isregistered
    string    是否是注册过的镜像，取值为“true”或者“false”
  __originalimagename
    string    父镜像ID。公共镜像或通过文件创建的私有镜像，取值为空
  __os_bit
    string    操作系统位数，一般取值为“32”或者“64”
  __os_type
    string    操作系统类型，目前取值Linux， Windows，Other
  __os_version
    string    操作系统具体版本
  __platform
    string    镜像平台分类
  __productcode
    string    市场镜像的产品ID
  __support_diskintensive
    string    镜像来源表示该镜像支持密集存储。如果镜像支持密集存储性能，则值为true，否则无需增加该属性。
  __support_highperformance
    string    表示该镜像支持高计算性能。如果镜像支持高计算性能，则值为true，否则无需增加该属性。
  __support_kvm
    string    如果镜像支持KVM，取值为true，否则无需增加该属性。
  __support_kvm_gpu_type
    string    表示该镜像是支持KVM虚拟化平台下的GPU类型，如果不支持KVM虚拟机下GPU类型，无需添加该属性。该属性与“__support_xen”和“__support_kvm”属性不共存。
  __support_kvm_infiniband
    string    如果镜像支持KVM虚拟化下Infiniband网卡类型，取值为true。否则，无需添加该属性。该属性与“__support_xen”属性不共存。
  __support_largememory
    string    表示该镜像支持超大内存。如果镜像支持超大内存，取值为true，否则无需增加该属性。
  __support_xen
    string    如果镜像支持XEN，取值为true，否则无需增加该属性。
  __support_xen_gpu_type
    string    表示该镜像是支持XEN虚拟化平台下的GPU优化类型，如果不支持XEN虚拟化下GPU类型，无需添加该属性            。该属性与“__support_xen”和“__support_kvm”属性不共存。
  __support_xen_hana
    string    如果镜像支持XEN虚拟化下HANA类型，取值为true。否则，无需添加该属性。该属性与“__support_xen”             和“__support_kvm”属性不共存。
  __system_support_market
    boolean    表示当前镜像是否支持发布为市场镜像,true表示支持,false 表示不支持
  checksum
    string    目前暂时不使用
  container_format
    string    容器类型
  created_at
    string    创建时间。格式为UTC时间
  disk_format
    string    镜像的格式，目前支持vhd，zvhd、raw，qcow2。默认值是vhd
  enterprise_project_id
    string    表示当前镜像所属的企业项目。取值为0或无该值，表示属于default企业项目，取值为UUID，表示属于该UUID对应的企业项目。
  file
    string    镜像文件下载和上传链接
  id
    string    镜像ID
  min_disk
    integer    镜像运行需要的最小磁盘容量，单位为GB。取值为40～1024GB。
  min_ram
    integer    镜像运行需要的最小内存，单位为MB。参数取值依据弹性云服务器的规格限制，默认设置为0
  name
    string    镜像名称。
    名称的首尾字母不能为空格。
    名称的长度至为1～128位。
    名称包含以下4种字符：
    大写字母
    小写字母
    数字
    特殊字符包含-、.、_、空格和中文。
  owner
    string    镜像属于哪个租户
  protected
    boolean    是否是受保护的，受保护的镜像不允许删除。取值为true或false
  schema
    string    镜像视图
  self
    string    镜像链接信息
  size
    integer    目前暂时不使用
  status
    string    镜像状态。取值如下：queued：表示镜像元数据已经创建成功，等待 上传镜像文件。saving：表示镜像 正在上传文件到后端存储。deleted：表示镜像已经删除。killed：表示镜像上传错误。active：表示镜像可以正常使用
  tags.[N]
    array<string>    镜像标签列表
  updated_at
    string    更新时间。格式为UTC时间
  virtual_env_type
    string    镜像使用环境类型：FusionCompute，Ironic，DataImage。如果弹性云服务器镜像，则取值为FusionCompute，如果是数据卷镜像则取Dat            aImage，如果是裸金属服务器镜像，则取值是Ironic
  virtual_size
    integer    目前暂时不使用
  visibility
    string    是否被其他租户可见，取值为private、public或shared
  __support_fc_inject
    string    表示当前镜像支持CloudInit密码/密钥注入方式，建议设置为"true"或者"false"。
    如果取值为"true"，表示该镜像不支持CloudInit注入密码/密钥，其他取值时表示支持CloudInit注入密钥/密码。
  hw_firmware_type
    string    云服务器的启动方式。目前支持：
    bios：表示bios引导启动。
    uefi：表示uefi引导启动。
  __support_arm
    string    是否是ARM架构类型的镜像，取值为“true”或者“false”。
  max_ram
    string    镜像支持的最大内存，单位为MB。取值可以参考云服务器规格限制，一般不设置。
  __system__cmkid
    string    加密镜像所使用的密钥ID。
  __os_feature_list
    string    镜像附加属性。该属性采用JSON格式来标识镜像支持的高级特性清单。
  __account_code
    string    收费镜像标识。
  hw_vif_multiqueue_enabled
    string    镜像是否支持网卡多队列。取值为“true”或者“false”。
  __is_offshelved
    string    表示当前市场镜像是否下架。true：已下架 false：未下架
  __lazyloading
    string    镜像是否支持延迟加载。取值为“True”或“False”。
  __root_origin
    string    表示当前镜像来源是从外部导入。取值：file。
  __sequence_num
    string    表示当前镜像对应云服务器的系统盘插槽位置。目前暂时不用
  active_at
    string    镜像状态变为正常的时间。
  __support_agent_list
    string    镜像是否支持企业主机安全或主机监控。
    hss：企业主机安全
    ces：主机监控
  __image_displayname
    string    对外展示名称。
  __support_amd
    string    是否是AMD架构类型的镜像。取值为“true”或者“false”。
  __support_kvm_hi1822_hisriov
    string    如果镜像支持sriov直通，取值为true，否则无需增加该属性。
  __support_kvm_hi1822_hivirtionet
    string    如果镜像支持Virtio-net直通规格，取值为true，否则无需增加该属性。
  os_shutdown_timeout
    string    设置虚拟机的优雅关机超时时间，设置范围为60-300，默认为60（取值为整数，单位为秒）。
    云服务器在优雅关机超时后会触发强制关机，避免实例长时间处于关机状态中。
    当您的云服务器关机过程中由于特定软件的状态、保存等原因导致优雅关机时间过长，会触发超时强制关机。
    您可以通过设置镜像该字段，使得发放的云服务器优雅关机超时时间变长。
    该字段当前只影响弹性云服务器，不影响裸金属服务器。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "__backup_id": "",
  "__data_origin": null,
  "__description": "ims test",
  "__image_size": "449261568",
  "__image_source_type": "uds",
  "__imagetype": "private",
  "__isregistered": "true",
  "__originalimagename": "33ad552d-1149-471c-8190-ff6776174a00",
  "__os_bit": "64",
  "__os_type": "Linux",
  "__os_version": "Ubuntu 14.04 server 64bit",
  "__platform": "Ubuntu",
  "__productcode": "",
  "__support_fc_inject": "true",
  "checksum": "99914b932bd37a50b983c5e7c90ae93b",
  "container_format": "bare",
  "created_at": "2015-12-04T09:45:33Z",
  "deleted": false,
  "deleted_at": null,
  "disk_format": "vhd",
  "file": "/v2/images/33ad552d-1149-471c-8190-ff6776174a00/file",
  "hw_firmware_type": "bios",
  "id": "33ad552d-1149-471c-8190-ff6776174a00",
  "min_disk": 40,
  "min_ram": 0,
  "name": "ims_test",
  "owner": "0b1e494e2660441a957313163095fe5c",
  "protected": false,
  "schema": "/v2/schemas/image",
  "self": "/v2/images/33ad552d-1149-471c-8190-ff6776174a00",
  "size": 2,
  "status": "active",
  "tags": [],
  "updated_at": "2015-12-08T02:30:49Z",
  "virtual_env_type": "FusionCompute",
  "virtual_size": 0,
  "visibility": "private"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
