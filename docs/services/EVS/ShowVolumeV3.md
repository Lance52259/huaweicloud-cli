# ShowVolumeV3

查询单个云硬盘的详细信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/os-vendor-volumes/{{volume_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID。
```

## 请求示例

```bash
hcloud EVS ShowVolumeV3 --cli-profile=profileName --project_id=value --volume_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volume.id
    string    云硬盘的ID。
  volume.links.[N].href
    string    对应的快捷链接。
  volume.links.[N].rel
    string    快捷链接标记名称。
  volume.name
    string    云硬盘名称。
  volume.status
    string    云硬盘状态，请参见[云硬盘状态](https://support.huaweicloud.com/api-evs/evs_04_0040.html)。
  volume.attachments.[N].attached_at
    string    挂载的时间信息。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.attachments.[N].attachment_id
    string    挂载信息对应的ID。
  volume.attachments.[N].device
    string    挂载点。
  volume.attachments.[N].host_name
    string    云硬盘挂载到的云服务器对应的物理主机的名称。
  volume.attachments.[N].id
    string    挂载的资源ID。
  volume.attachments.[N].server_id
    string    云硬盘挂载到的云服务器的 ID。
  volume.attachments.[N].volume_id
    string    云硬盘ID。
  volume.availability_zone
    string    云硬盘所属的AZ信息。
  volume.os-vol-host-attr:host
    string    预留属性。
  volume.source_volid
    string    源云硬盘ID，如果是从源云硬盘创建，则有值。
    
    当前云硬盘服务不支持该字段。
  volume.snapshot_id
    string    快照ID，如果是从快照创建，则有值。
  volume.description
    string    云硬盘描述。
  volume.created_at
    string    云硬盘创建时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.os-vol-tenant-attr:tenant_id
    string    云硬盘所属的租户ID。租户ID就是项目ID。
  volume.volume_image_metadata.{*}
    object    云硬盘镜像的元数据。
    > 说明：
    > 
    > 关于“volume_image_metadata”字段的详细说明，具体请参见："[查询镜像详情](https://support.huaweicloud.com/api-ims/ims_03_0703.html)"。
  volume.volume_type
    string    云硬盘类型。
    目前支持"SATA"，"SAS"，"GPSSD"，"SSD"，"ESSD"，"GPSSD2","ESSD2"七种。
    
    - "SATA"为普通IO云硬盘
    - "SAS"为高IO云硬盘
    - "GPSSD"为通用型SSD云硬盘
    - "SSD"为超高IO云硬盘
    - "ESSD"为极速IO云硬盘
    - "GPSSD2"为通用型SSD V2云硬盘
    - "ESSD2"为极速型SSD V2云硬盘
  volume.size
    integer    云硬盘大小，单位为GB。
  volume.consistencygroup_id
    string    预留属性。
  volume.bootable
    string    是否为启动云硬盘。
    true：表示为启动云硬盘。
    false：表示为非启动云硬盘。
  volume.metadata.{*}
    object    云硬盘的元数据。
     __system__cmkid metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    > 
    > 请求获取密钥ID的方法请参考："[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)"。
    
    __system__encrypted
    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    不指定该字段时，云硬盘的加密属性与数据源保持一致，如果不是从数据源创建的场景，则默认不加密。
    
    full_clone
    从快照创建云硬盘时的创建方式。
    * 0表示使用链接克隆方式。
    * 1表示使用全量克隆方式。
    
    hw:passthrough
    * true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    * false表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    * 该字段不存在时，云硬盘默认为VBD类型。
    
    orderID
    metadata中的表示云硬盘计费类型的字段。
    当该字段有值时，表示该云硬盘的计费类型为包周期计费，否则计费类型为按需计费。
  volume.updated_at
    string    云硬盘更新时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.encrypted
    boolean    当前云硬盘服务不支持该字段。
  volume.replication_status
    string    预留属性。
  volume.os-volume-replication:extended_status
    string    预留属性。
  volume.os-vol-mig-status-attr:migstat
    string    预留属性。
  volume.os-vol-mig-status-attr:name_id
    string    预留属性。
  volume.shareable
    string    是否为共享云硬盘。true为共享盘，false为普通云硬盘。
    该字段已经废弃，请使用multiattach。
  volume.user_id
    string    预留属性。
  volume.service_type
    string    服务类型，结果为EVS、DSS、DESS。
  volume.multiattach
    boolean    是否为共享云硬盘。
  volume.dedicated_storage_id
    string    云硬盘所属的专属存储池ID。
  volume.dedicated_storage_name
    string    云硬盘所属的专属存储池的名称。
  volume.tags.{*}
    string    云硬盘的标签。
    如果云硬盘有标签，则会有该字段，否则该字段为空。
  volume.wwn
    string    云硬盘挂载时的唯一标识。
  volume.enterprise_project_id
    string    云硬盘上绑定的企业项目ID。
    > 说明：
    > 
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见："[企业管理用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0123692049.html)"。
  volume.serial_number
    string    云硬盘序列号。
    只有SCSI类型的非双活卷才会返回该字段，用于与虚拟机中的盘做对应关系。
  volume.iops.frozened
    boolean    冻结标签。
  volume.iops.id
    string    云硬盘iops标识。
  volume.iops.total_val
    integer    iops大小。
  volume.throughput.frozened
    boolean    冻结标签。
  volume.throughput.id
    string    云硬盘吞吐量标识。
  volume.throughput.total_val
    integer    吞吐量大小。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volume": {
    "attachments": [],
    "availability_zone": "az-dc-1",
    "backup_id": "null",
    "bootable": "false",
    "consistencygroup_id": null,
    "created_at": "2016-02-03T02:19:11.723797",
    "dedicated_storage_id": null,
    "dedicated_storage_name": null,
    "description": "auto-created_from_restore_from_backup",
    "encrypted": false,
    "enterprise_project_id": "5aa119a8-d25b-45a7-8d1b-88e127885635",
    "id": "591ac654-26d8-41be-bb77-4f90699d2d41",
    "links": [
      {
        "href": "https://volume.az0.dc1.domainname.com/v3/40acc331ac784f34842ba4f08ff2be48/volumes/591ac654-26d8-41be-bb77-4f90699d2d41",
        "rel": "self"
      },
      {
        "href": "https://volume.az0.dc1.domainname.com/40acc331ac784f34842ba4f08ff2be48/volumes/591ac654-26d8-41be-bb77-4f90699d2d41",
        "rel": "bookmark"
      }
    ],
    "metadata": {},
    "multiattach": true,
    "name": "restore_backup_0115efb3-678c-4a9e-bff6-d3cd278238b9",
    "os-vol-host-attr:host": "az-dc-1#SSD",
    "os-vol-mig-status-attr:migstat": null,
    "os-vol-mig-status-attr:name_id": null,
    "os-vol-tenant-attr:tenant_id": "40acc331ac784f34842ba4f08ff2be48",
    "os-volume-replication:extended_status": null,
    "replication_status": "disabled",
    "service_type": "EVS",
    "size": 40,
    "snapshot_id": null,
    "source_volid": null,
    "status": "error_restoring",
    "tags": {
      "key1": "value1",
      "key2": "value2"
    },
    "updated_at": "2016-02-03T02:19:29.895237",
    "user_id": "fd03ee73295e45478d88e15263d2ee4e",
    "volume_image_metadata": null,
    "volume_type": null,
    "wwn": "688860300000d136fa16f48f05992360"
  }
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
