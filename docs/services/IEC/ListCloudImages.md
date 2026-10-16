# ListCloudImages

查询租户在某个云Region的可见镜像列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/cloudimages/{{region_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --region_id
    required    string    path    华为云区域ID
  --__imagetype
    optional    string    query    镜像类型，目前支持以下类型：
    
    - 公共镜像：gold 
    - 私有镜像：private
  --__isregistered
    optional    string    query    镜像是否可用，取值为true/false。
    > 查询公共镜像时，该参数无效。
  --__os_type
    optional    string    query    镜像系统类型，取值如下：
    
    - Linux
    - Windows
    - Other
  --__support_diskintensive
    optional    string    query    表示该镜像支持密集存储。如果镜像支持密集存储性能，则值为true，否则无需增加该属性。
  --__support_highperformance
    optional    string    query    表示该镜像支持高计算性能。如果镜像支持高计算性能，则值为true，否则无需增加该属性。
  --__support_kvm
    optional    string    query    如果镜像支持KVM，取值为true，否则无该属性。
  --__support_kvm_gpu_type
    optional    string    query    如果镜像是支持KVM虚拟化平台下的GPU类型，取值为“V100_vGPU”或者“RTX5000”，否则无该属性。
  --__support_kvm_infiniband
    optional    string    query    如果镜像支持KVM虚拟化下Infiniband网卡类型，取值为true。否则，无需添加该属性。
    
    该属性与“__support_xen”属性不共存。
  --__support_largememory
    optional    string    query    表示该镜像支持超大内存。如果镜像支持超大内存，取值为true，否则无需增加该属性。
  --__support_xen
    optional    string    query    如果镜像支持XEN，取值为true，否则无需增加该属性。
  --__support_xen_gpu_type
    optional    string    query    表示该镜像是支持XEN虚拟化平台下的GPU优化类型。如果不支持XEN虚拟化下GPU类型，无需添加该属性。该属性与“__support_xen”和“__support_kvm”属性不共存。
  --__support_xen_hana
    optional    string    query    如果镜像支持XEN虚拟化下HANA类型，取值为true。否则，无需添加该属性。
    
    该属性与“__support_xen”和“__support_kvm”属性不共存。
  --id
    optional    string    query    镜像ID，精确匹配。
  --limit
    optional    integer    query    用于分页，表示查询几条镜像记录，取值为正整数，最大（默认）取值为500
  --marker
    optional    string    query    用于分页，表示从哪个镜像开始查询，取值为镜像ID。
  --name
    optional    string    query    镜像名称，匹配规则为精确匹配。
  --owner
    optional    string    query    镜像属于哪个租户。
  --protected
    optional    string    query    镜像是否是受保护，取值为true/false，一般查询公共镜像时候取值为true，查询私有镜像可以不指定。
  --sort_dir
    optional    string    query    用于排序，表示升序还是降序，取值为asc和desc，与sort_key一起组合使用，默认为降序desc。
  --sort_key
    optional    string    query    用于排序，表示按照哪个字段排序，取值为镜像属性name、status、disk_format、created_at，默认取值为created_at。
  --status
    optional    string    query    镜像状态。取值如下：
    
    - saving：表示镜像正在上传文件到后端存储 
    - deleted：表示镜像已经删除 
    - killed：表示镜像上传错误 
    - active：表示镜像可以正常使用
  --virtual_env_type
    optional    string    query    镜像使用环境类型。
    
    目前仅支持系统盘镜像，取值为：FusionCompute
  --visibility
    optional    string    query    是否被其他租户可见，取值如下：
    
    - public：公共镜像 
    - private：私有镜像
```

## 请求示例

1. 执行 `hcloud IEC ListCloudImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListCloudImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "region_id": "value"
  },
  "query": {
    "__imagetype": "value",
    "__isregistered": "value",
    "__os_type": "value",
    "__support_diskintensive": "value",
    "__support_highperformance": "value",
    "__support_kvm": "value",
    "__support_kvm_gpu_type": "value",
    "__support_kvm_infiniband": "value",
    "__support_largememory": "value",
    "__support_xen": "value",
    "__support_xen_gpu_type": "value",
    "__support_xen_hana": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "owner": "value",
    "protected": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "virtual_env_type": "value",
    "visibility": "value"
  }
}
```

```bash
hcloud IEC ListCloudImages --cli-profile=profileName --cli-jsonInput=request.json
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
    string    是否被其他租户可见，取值为private或public
  images.[N].hw_firmware_type
    string    云服务器的启动方式。目前支持：
    bios：表示bios引导启动。
    uefi：表示uefi引导启动。
  images.[N].__support_arm
    string    是否是ARM架构类型的镜像，取值为“true”或者“false”。
  images.[N].max_ram
    string    镜像支持的最大内存，单位为MB。取值可以参考云服务器规格限制，一般不设置。
  images.[N].hw_vif_multiqueue_enabled
    string    镜像是否支持网卡多队列。取值为“true”或者“false”。
  images.[N].__root_origin
    string    表示当前镜像来源是从外部导入。取值：file。
  images.[N].__sequence_num
    string    表示当前镜像对应云服务器的系统盘插槽位置。目前暂时不用
  images.[N].__support_amd
    string    是否是AMD架构类型的镜像。取值为“true”或者“false”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "images": [
    {
      "__imagetype": "private",
      "__isregistered": true,
      "__os_type": "Linux",
      "__os_version": "CentOS 7.4 64bit",
      "__platform": "CentOS",
      "__support_arm": "true",
      "__support_gpu_t4": "true",
      "created_at": "2020-12-30T03:23:29Z",
      "data_source": "instance:a7c6deda-99eb-4f58-b7b4-04a36b75401b",
      "deleted": false,
      "deleted_at": "",
      "disk_format": "zvhd2",
      "hw_firmware_type": "uefi",
      "id": "633724a7-4a4e-11eb-8f73-fa1640aee23e",
      "min_disk": 40,
      "min_ram": 0,
      "name": "ces",
      "owner": "2b76febbe5d34eac85d26435c1f15809",
      "protected": false,
      "self": "/v1/self/633724a7-4a4e-11eb-8f73-fa1640aee23e",
      "status": "active",
      "updated_at": "2020-12-30T03:30:36Z",
      "virtual_env_type": "FusionCompute",
      "visibility": "private"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
