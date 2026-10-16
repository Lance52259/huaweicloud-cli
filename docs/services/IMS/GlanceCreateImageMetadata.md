# GlanceCreateImageMetadata

创建镜像元数据。调用创建镜像元数据接口成功后，只是创建了镜像的元数据，镜像对应的实际镜像文件并不存在

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v2/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --__os_version
    optional    string    body    镜像的操作系统具体版本,如果未指定__os_version，则默认设置为Other Linux(64 bit)，不保证该镜像能成功创建虚拟机以及通过该镜像创建的虚拟机能够正常使用。
  --container_format
    optional    string    body    容器格式。默认取值为bare。
  --disk_format
    optional    string    body    镜像文件格式。目前支持vhd，zvhd、zvhd2、raw，qcow2。默认取值为vhd
  --min_disk
    optional    integer    body    镜像运行需要的最小磁盘，单位为GB 。必须大于镜像系统盘容量，否则创建云主机云服务器可能失败。
  --min_ram
    optional    integer    body    镜像运行需要的最小内存，单位为MB。参数取值依据云主机云服务器的规格限制。默认取值为0。
  --name
    optional    string    body    镜像名称，如果未指定name的取值，则默认为空，但是使用该镜像创建虚拟机会失败。名称的长度为1-255位。
  --protected
    optional    boolean    body    镜像是否被保护，保护后的镜像不可删除。默认取值为false。
  --tags.[N]
    optional    array<string>    body    镜像标签列表。长度为1-255位。默认为空。
  --visibility
    optional    string    body    其他租户是否可见。默认取值为private。创建镜像元数据时，visibility取值只能为private。
```

## 请求示例

1. 执行 `hcloud IMS GlanceCreateImageMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS GlanceCreateImageMetadata --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "__os_version": "value",
    "container_format": "value",
    "disk_format": "value",
    "min_disk": 1,
    "min_ram": 1,
    "name": "value",
    "protected": true,
    "tags": [
      {}
    ],
    "visibility": "value"
  }
}
```

```bash
hcloud IMS GlanceCreateImageMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  visibility
    string    其他租户是否可见。取值为private。
  name
    string    镜像名称，如果未指定name的取值，则默认为空，但是使用该镜像创建虚拟机会失败。名称的长度为1～128位。
  protected
    boolean    镜像是否被保护，保护后的镜像不可删除。取值为false
  container_format
    string    容器格式。取值为bare。
  disk_format
    string    镜像文件格式。目前支持vhd、zvhd、raw、qcow2。默认值是vhd。
  tags.[N]
    array<string>    镜像标签列表。长度为1～255位。
  min_ram
    integer    镜像运行最小内存，单位为MB。取值参考ECS规格限制，一般设置为0。云服务器的规格限制，请参见规格清单。
  min_disk
    integer    镜像运行需要的最小磁盘容量，单位为GB 。取值为40～1024GB。必须大于镜像系统盘容量，否则创建云主机云服务器可能失败。
  status
    string    镜像状态。取值如下：queued：表示镜像元数据已经创建成功，等待上传镜像文件。saving：表示镜像正在上传文件到后端存储。deleted：表示镜像已经删除。killed：表示镜像上传错误。active：表示镜像可以正常使用。
  created_at
    string    创建时间。格式为UTC时间。
  updated_at
    string    更新时间。格式为UTC时间。
  self
    string    本镜像链接。
  id
    string    镜像ID，用户调用创建镜像接口后，需保存该镜像的ID，用来调用上传镜像接口完成镜像上传。
  file
    string    上传下载镜像文件的地址链接。
  schema
    string    视图链接。
  __image_source_type
    string    镜像后端存储类型，目前支持uds。
  __image_size
    string    镜像大小。单位为字节。
  __isregistered
    string    镜像是否注册。只有已注册的镜像才能在Portal界面上查询到。取值为true。
  __os_version
    string    镜像的操作系统具体版本。
  __os_type
    string    镜像的操作系统类型，取值由__os_version确定。支持Windows、Linux和other。
  __platform
    string    表示镜像支持的操作系统平台。取值由__os_version确定
  __os_bit
    string    表示操作系统位数。取值由__os_version确定，取值为32或64。
  __imagetype
    string    镜像类型。取值为private，表示私有镜像。
  virtual_env_type
    string    平台类型。镜像使用环境类型：FusionCompute、Ironic、DataImage。如果是云主机云服务器镜像，则取值为FusionCompute。如果是数据卷镜像则取值是DataImage。如果是物理机裸金属服务器镜像，则取值是Ironic。
  owner
    string    镜像所属项目ID。
  virtual_size
    integer    镜像虚拟大小。单位为字节。
  properties
    object    镜像属性的集合，不表示具体的镜像属性
  __root_origin
    string    表示当前镜像来源是从外部导入。取值：file
  checksum
    string    镜像文件md5值。
  size
    integer    目前暂时不使用。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "__image_size": "0",
  "__image_source_type": "uds",
  "__imagetype": "private",
  "__isregistered": "true",
  "__os_bit": "64",
  "__os_type": "Linux",
  "__os_version": "Ubuntu 14.04 server 64bit",
  "__platform": "Ubuntu",
  "container_format": "bare",
  "created_at": "2016-06-02T07:49:48Z",
  "disk_format": "vhd",
  "file": "/v2/images/4ca46bf1-5c61-48ff-b4f3-0ad4e5e3ba86/file",
  "id": "4ca46bf1-5c61-48ff-b4f3-0ad4e5e3ba86",
  "min_disk": 1,
  "min_ram": 1024,
  "name": "test",
  "owner": "b912fb4a4c464b568ecfca1071b21b10",
  "protected": false,
  "schema": "/v2/schemas/image",
  "self": "/v2/images/4ca46bf1-5c61-48ff-b4f3-0ad4e5e3ba86",
  "status": "queued",
  "tags": [
    "test",
    "image"
  ],
  "updated_at": "2016-06-02T07:49:49Z",
  "virtual_env_type": "FusionCompute",
  "visibility": "private"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
