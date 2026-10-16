# ListVolumesByTags

通过标签查询云硬盘资源实例详情。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudvolumes/resource_instances/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    操作标识。
    
    根据标签查询云硬盘实例详情时使用“filter”。
  --tags.[N].key
    required    string    body    标签键。
  --tags.[N].values.[N]
    required    array<string>    body    标签值。
    
    标签列表中最多包含10个value。
    标签列表中的标签value值不允许重复。
    标签列表如果为空列表，表示匹配任意值。标签列表中多个value之间是“或”的关系，在key已经满足要求的前提下，云硬盘满足请求中的某个value就会匹配出来。
  --limit
    optional    integer    body    查询记录数。最小值1，最大值1000，默认为1000。返回的结果中记录数不超过limit值
  --matches.[N].key
    optional    string    body    键。取值范围如下：
    resource_name：资源名称。
    service_type：服务类型。
  --matches.[N].value
    optional    string    body    值。最大长度255个字符。
    key为“resource_name”时，value为模糊匹配。
  --offset
    optional    integer    body    索引位置。最小值0，默认为0。返回的结果中第一条记录为符合查询条件的第“offset值+1”条记录
```

## 请求示例

1. 执行 `hcloud EVS ListVolumesByTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListVolumesByTags --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "limit": 1,
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "offset": 1,
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EVS ListVolumesByTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    符合查询条件的云硬盘资源个数
  resources.[N].resource_id
    string    资源ID。
  resources.[N].resource_name
    string    资源名称。
  resources.[N].resource_detail.id
    string    云硬盘的ID。
  resources.[N].resource_detail.links.[N].href
    string    对应的快捷链接。
  resources.[N].resource_detail.links.[N].rel
    string    快捷链接标记名称。
  resources.[N].resource_detail.name
    string    云硬盘名称。
  resources.[N].resource_detail.status
    string    云硬盘状态，请参见[云硬盘状态](https://support.huaweicloud.com/api-evs/evs_04_0040.html)。
  resources.[N].resource_detail.attachments.[N].attached_at
    string    挂载的时间信息。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  resources.[N].resource_detail.attachments.[N].attachment_id
    string    挂载信息对应的ID。
  resources.[N].resource_detail.attachments.[N].device
    string    挂载点。
  resources.[N].resource_detail.attachments.[N].host_name
    string    云硬盘挂载到的云服务器对应的物理主机的名称。
  resources.[N].resource_detail.attachments.[N].id
    string    挂载的资源ID。
  resources.[N].resource_detail.attachments.[N].server_id
    string    云硬盘挂载到的云服务器的 ID。
  resources.[N].resource_detail.attachments.[N].volume_id
    string    云硬盘ID。
  resources.[N].resource_detail.availability_zone
    string    云硬盘所属的AZ信息。
  resources.[N].resource_detail.os-vol-host-attr:host
    string    预留属性。
  resources.[N].resource_detail.source_volid
    string    源云硬盘ID，如果是从源云硬盘创建，则有值。
    
    当前云硬盘服务不支持该字段。
  resources.[N].resource_detail.snapshot_id
    string    快照ID，如果是从快照创建，则有值。
  resources.[N].resource_detail.description
    string    云硬盘描述。
  resources.[N].resource_detail.created_at
    string    云硬盘创建时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  resources.[N].resource_detail.os-vol-tenant-attr:tenant_id
    string    云硬盘所属的租户ID。租户ID就是项目ID。
  resources.[N].resource_detail.volume_image_metadata.{*}
    object    云硬盘镜像的元数据。
    > 说明：
    > 
    > 关于“volume_image_metadata”字段的详细说明，具体请参见："[查询镜像详情](https://support.huaweicloud.com/api-ims/ims_03_0703.html)"。
  resources.[N].resource_detail.volume_type
    string    云硬盘类型。
    目前支持“SSD”，“SAS”和“SATA”三种。
    “SSD”为超高IO云硬盘
    “SAS”为高IO云硬盘
    “SATA”为普通IO云硬盘
  resources.[N].resource_detail.size
    integer    云硬盘大小，单位为GB。
  resources.[N].resource_detail.consistencygroup_id
    string    预留属性。
  resources.[N].resource_detail.bootable
    string    是否为启动云硬盘。
    true：表示为启动云硬盘。
    false：表示为非启动云硬盘。
  resources.[N].resource_detail.metadata.__system__cmkid
    string    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    > 说明：
    > 
    > 请求获取密钥ID的方法请参考："[查询密钥列表](https://support.huaweicloud.com/api-dew/dew_02_0017.html)"。
  resources.[N].resource_detail.metadata.__system__encrypted
    string    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    不指定该字段时，云硬盘的加密属性与数据源保持一致，如果不是从数据源创建的场景，则默认不加密。
  resources.[N].resource_detail.metadata.hw:passthrough
    string    * true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    * false表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    * 该字段不存在时，云硬盘默认为VBD类型。
  resources.[N].resource_detail.metadata.orderID
    string    metadata中的表示云硬盘计费类型的字段。
    当该字段有值时，表示该云硬盘的计费类型为包周期计费，否则计费类型为按需计费。
  resources.[N].resource_detail.updated_at
    string    云硬盘更新时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  resources.[N].resource_detail.encrypted
    boolean    当前云硬盘服务不支持该字段。
  resources.[N].resource_detail.replication_status
    string    预留属性。
  resources.[N].resource_detail.os-volume-replication:extended_status
    string    预留属性。
  resources.[N].resource_detail.os-vol-mig-status-attr:migstat
    string    预留属性。
  resources.[N].resource_detail.os-vol-mig-status-attr:name_id
    string    预留属性。
  resources.[N].resource_detail.shareable
    boolean    是否为共享云硬盘。true为共享盘，false为普通云硬盘。
    该字段已经废弃，请使用multiattach。
  resources.[N].resource_detail.user_id
    string    预留属性。
  resources.[N].resource_detail.service_type
    string    服务类型，结果为EVS、DSS、DESS。
  resources.[N].resource_detail.multiattach
    boolean    是否为共享云硬盘。
  resources.[N].resource_detail.dedicated_storage_id
    string    云硬盘所属的专属存储池ID。
  resources.[N].resource_detail.dedicated_storage_name
    string    云硬盘所属的专属存储池的名称。
  resources.[N].resource_detail.tags.{*}
    string    云硬盘的标签。
    如果云硬盘有标签，则会有该字段，否则该字段为空。
  resources.[N].resource_detail.wwn
    string    云硬盘挂载时的唯一标识。
  resources.[N].resource_detail.enterprise_project_id
    string    云硬盘上绑定的企业项目ID。
    > 说明：
    > 
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见："[企业管理用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0123692049.html)"。
  resources.[N].tags.[N].{*}
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": {
        "attachments": [
          {
            "attached_at": "2019-08-06T07:00:21.842812",
            "attachment_id": "1335f039-7a42-4d1e-be49-ac584db0ba0b",
            "device": "/dev/vda",
            "host_name": null,
            "id": "7fa6b592-ac75-460d-a28a-bb17429d1eb2",
            "server_id": "2080869e-ba46-4ea5-b45e-3191ac0f1d54",
            "volume_id": "7fa6b592-ac75-460d-a28a-bb17429d1eb2"
          }
        ],
        "availability_zone": "kvmxen.dc1",
        "bootable": "true",
        "created_at": "2019-08-06T06:59:03.056682",
        "dedicated_storage_id": null,
        "dedicated_storage_name": null,
        "description": "",
        "enterprise_project_id": "0",
        "id": "7fa6b592-ac75-460d-a28a-bb17429d1eb2",
        "links": [
          {
            "href": "https://volume.Region.dc1.domainname.com/v2/051375756c80d5eb2ff0c014498645fb/volumes/7fa6b592-ac75-460d-a28a-bb17429d1eb2",
            "rel": "self"
          },
          {
            "href": "https://volume.Region.dc1.domainname.com/051375756c80d5eb2ff0c014498645fb/volumes/7fa6b592-ac75-460d-a28a-bb17429d1eb2",
            "rel": "bookmark"
          }
        ],
        "metadata": {},
        "multiattach": false,
        "name": "resource1",
        "os-vol-host-attr:host": "az21.dc1#2",
        "os-vol-mig-status-attr:migstat": null,
        "os-vol-mig-status-attr:name_id": null,
        "os-vol-tenant-attr:tenant_id": "051375756c80d5eb2ff0c014498645fb",
        "os-volume-replication:extended_status": null,
        "replication_status": "disabled",
        "service_type": "EVS",
        "shareable": false,
        "size": 40,
        "snapshot_id": null,
        "status": "in-use",
        "updated_at": "2019-08-09T06:19:35.874737",
        "user_id": "75f26e17348643bfb7718578b04635c2",
        "volume_image_metadata": {
          "__description": "",
          "__image_cache_type": "Not_Cache",
          "__image_location": "192.149.46.200:5443:pcsimssouthchina:c6c153a6-dde8-4bac-8e40-3d7619436934",
          "__image_size": "911269888",
          "__image_source_type": "uds",
          "__imagetype": "gold",
          "__isregistered": "true",
          "__os_bit": "64",
          "__os_type": "Linux",
          "__os_version": "CentOS 7.3 64bit",
          "__platform": "CentOS",
          "__quick_start": "False",
          "__support_kvm": "true",
          "__support_xen": "true",
          "checksum": "d41d8cd98f00b204e9800998ecf8427e",
          "container_format": "bare",
          "disk_format": "zvhd2",
          "file_format": "zvhd2",
          "image_id": "c6c153a6-dde8-4bac-8e40-3d7619436934",
          "image_name": "test-hua-centos7.3-0725",
          "min_disk": "20",
          "min_ram": "0",
          "size": "0",
          "virtual_env_type": "FusionCompute"
        },
        "volume_type": "SAS"
      },
      "resource_id": "7fa6b592-ac75-460d-a28a-bb17429d1eb2",
      "resource_name": "resource1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key1",
          "value": "value2"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
