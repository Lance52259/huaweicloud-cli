# ShowDisk

查询单个云硬盘的详细信息。该接口已废弃，请使用性能更佳的接口。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/os-vendor-volumes/{{volume_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID
```

## 请求示例

```bash
hcloud EVS ShowDisk --cli-profile=profileName --project_id=value --volume_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volume.attachments.[N].attached_at
    string    挂载的时间信息。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.attachments.[N].attachment_id
    string    挂载信息对应的ID。
  volume.attachments.[N].device
    string    挂载点
  volume.attachments.[N].host_name
    string    云硬盘挂载到的云服务器云主机对应 的物理主机的名称。
  volume.attachments.[N].id
    string    挂载的资源ID
  volume.attachments.[N].server_id
    string    云硬盘挂载到的云服务器云主机的 ID。
  volume.attachments.[N].volume_id
    string    云硬盘ID
  volume.availability_zone
    string    云硬盘所属的AZ信息。
  volume.bootable
    string    是否为可启动云硬盘。
  volume.consistencygroup_id
    string    所属一致性组ID。
  volume.count
    string    已查询出的云硬盘列表中云硬盘的 数量
  volume.created_at
    string    云硬盘创建时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.dedicated_storage_id
    string    云硬盘所属的专属存储池ID
  volume.dedicated_storage_name
    string    云硬盘所属的专属存储池的名称
  volume.description
    string    云硬盘描述。
  volume.encrypted
    boolean    是否为加密云硬盘。
  volume.enterprise_project_id
    string    云硬盘上绑定的企业项目ID。 当前云硬盘服务不支持该字段
  volume.id
    string    云硬盘ID。
  volume.links.[N].href
    string    对应的快捷链接。
  volume.links.[N].rel
    string    快捷链接标记名称。
  volume.metadata.__system__cmkid
    string    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
  volume.metadata.__system__encrypted
    string    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    该字段不存在时，云硬盘默认为不加密。
  volume.metadata.full_clone
    string    从快照创建云硬盘时，字段的值为0表示使用link克隆方式。
  volume.metadata.hw:passthrough
    string    metadata中的表示云硬盘设备类型的字段。
    - true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    - false表示云硬盘的设备类型为VBD类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    - 该字段不存在时，云硬盘默认为VBD类型。
  volume.multiattach
    boolean    创建共享云硬盘的信息
  volume.name
    string    云硬盘名称。
  volume.os-vendor-extended:lock_check_endpoint
    string    检查锁是否有效的回调链接
  volume.os-vendor-extended:lock_scene
    string    云硬盘的加锁类型
  volume.os-vendor-extended:lock_source_id
    string    云硬盘的锁归属的资源ID
  volume.os-vendor-extended:lock_source_service
    string    云硬盘的锁归属的服务类型
  volume.os-vol-host-attr:host
    string    云硬盘所在的主机
  volume.os-vol-mig-status-attr:migstat
    string    预留属性
  volume.os-vol-mig-status-attr:name_id
    string    预留属性
  volume.os-vol-tenant-attr:tenant_id
    string    云硬盘所属的租户ID
  volume.os-volume-replication:driver_data
    string    预留属性
  volume.os-volume-replication:extended_status
    string    预留属性
  volume.replication_status
    string    预留属性
  volume.service_type
    string    服务类型，结果为EVS、DSS、 DESS。 服务类型，结果为EVS、DSS
  volume.shareable
    string    是否为可共享云硬盘。
  volume.size
    integer    云硬盘大小。
  volume.snapshot_id
    string    快照ID。
  volume.source_volid
    string    源云硬盘ID。
  volume.status
    string    云硬盘状态，请参见 [云硬盘状态](https://support.huaweicloud.com/api-evs/evs_04_0040.html)。
  volume.tags
    object    云硬盘的标签。
    
    如果云硬盘有标签，则会有该字段，否则该字段为空。
  volume.updated_at
    string    云硬盘更新时间。
  volume.user_id
    string    预留属性
  volume.volume_image_metadata
    object    如果云硬盘是从镜像创建的则会有该字段，否则该字段为空。
    说明：
    关于“volume_image_metadata”字段的详细说明，具体请参见[查询镜像详情（OpenStack原生）](https://support.huaweicloud.com/api-ims/ims_03_0703.html)。
  volume.volume_type
    string    云硬盘类型。
    
    目前支持"SATA"，"SAS"，"GPSSD"和"SSD"四种。
    
    - "SATA"为普通IO云硬盘
    - "SAS"为高IO云硬盘
    - "GPSSD"为通用型SSD云硬盘
    - "SSD"为超高IO云硬盘
  volume.wwn
    string    云硬盘挂载时的唯一标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volume": {
    "attachments": [],
    "availability_zone": "az-dc-1",
    "bootable": "false",
    "consistencygroup_id": null,
    "created_at": "2016-02-03T02:19:11.723797",
    "dedicated_storage_id": null,
    "dedicated_storage_name": null,
    "description": "auto-created_from_restore_from_backup",
    "encrypted": false,
    "id": "591ac654-26d8-41be-bb77-4f90699d2d41",
    "links": [
      {
        "href": "https://volume.az0.dc1.domainname.com/v2/40acc331ac784f34842ba4f08ff2be48/volumes/591ac654-26d8-41be-bb77-4f90699d2d41",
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
    "status": "available",
    "tags": {
      "key1": "value1",
      "key2": "value2"
    },
    "updated_at": "2016-02-03T02:19:29.895237",
    "user_id": "fd03ee73295e45478d88e15263d2ee4e",
    "volume_image_metadata": null,
    "volume_type": null,
    "wwn": " 688860300000d136fa16f48f05992360"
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
