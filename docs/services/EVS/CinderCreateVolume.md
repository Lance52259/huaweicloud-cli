# CinderCreateVolume

创建云硬盘。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/volumes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume.availability_zone
    required    string    body    指定要创建云硬盘的AZ。
    若指定的AZ不存在或指定的AZ和备份所在的AZ不同，则创云硬盘失败。
  --volume.volume_type
    required    string    body    云硬盘类型。
    
    目前支持"SATA", "SAS", "GPSSD, "SSD"和"ESSD"五种
    
    “SATA”为普通IO云硬盘
    “SAS”为高IO云硬盘
    "GPSSD"为通用型SSD云硬盘
    “SSD”为超高IO云硬盘
    “ESSD”为极速IO云硬盘
    当指定的云硬盘类型在avaliability_zone内不存在时，则创建云硬盘失败。
    
    说明：
    从快照创建云硬盘时，volume_type字段必须和快照源云硬盘保持一致。
    了解不同磁盘类型的详细信息，请参见 [磁盘类型及性能介绍](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
  --OS-SCH-HNT:scheduler_hints.dedicated_storage_id
    optional    string    body    专属分布式存储池id。
  --volume.backup_id
    optional    string    body    备份ID，从备份创建云硬盘时为必选。
  --volume.consistencygroup_id
    optional    string    body    一致性组ID，该参数表示此云硬盘属 于该一致性组，当前云硬盘服务不支 持该功能
  --volume.count
    optional    integer    body    批量创云硬盘的个数。如果无该参数，表明只创建1个云硬盘，目前最多支持批量创建100个。
    从备份创建云硬盘时，不支持批量创建，数量只能为“1”。
    
    如果发送请求时，将参数值设置为小数，则默认取小数点前的整数。
  --volume.description
    optional    string    body    云硬盘的描述。最大支持255个字节。
  --volume.imageRef
    optional    string    body    镜像ID，指定该参数表示创建云硬盘方式为从镜像创建。
    
    >说明：
    >不支持通过BMS的镜像创建BMS系统盘。
    >获取镜像ID的方法：请参见 [查询镜像列表](https://support.huaweicloud.com/api-ims/ims_03_0602.html)。
  --volume.metadata.__system__cmkid
    optional    string    body    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    > 说明：
    > 
    > 请求获取密钥ID的方法请参考："[查询密钥列表](https://support.huaweicloud.com/api-dew/dew_02_0017.html)"。
  --volume.metadata.__system__encrypted
    optional    string    body    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    不指定该字段时，云硬盘的加密属性与数据源保持一致，如果不是从数据源创建的场景，则默认不加密。
  --volume.metadata.hw:passthrough
    optional    string    body    * true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    * false表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    * 该字段不存在时，云硬盘默认为VBD类型。
  --volume.metadata.orderID
    optional    string    body    metadata中的表示云硬盘计费类型的字段。
    当该字段有值时，表示该云硬盘的计费类型为包周期计费，否则计费类型为按需计费。
  --volume.multiattach
    optional    boolean    body    创建共享云硬盘的信息。默认值为false。
    true：表示为共享云硬盘。
    false：表示为非共享云硬盘。
    请参见 [共享云硬盘及使用方法](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0032860759.html) 了解更多信息。
  --volume.name
    optional    string    body    云硬盘名称。最大支持255个字节。
  --volume.size
    optional    integer    body    云硬盘大小，单位为GB，其限制如下：
    系统盘：1GB-1024GB
    数据盘：10GB-32768GB
    创建空白云硬盘，size为必选，请在范围内根据需求自定义。
    
    从快照创建云硬盘时，size为必选，且云硬盘大小不能小于快照大小。
    
    从镜像创建云硬盘时，size为必选，且云硬盘大小不小于镜像属性中min_disk要求的最小云硬盘容量。
  --volume.snapshot_id
    optional    string    body    快照ID，指定该参数表示创建云硬盘方式为从快照创建云硬盘
  --volume.source_replica
    optional    string    body    该参数表示从磁盘的克隆来创建云硬 盘，当前云硬盘服务不支持该功能
  --volume.source_volid
    optional    string    body    源云硬盘ID，指定该参数表示创建云 硬盘方式为从源云硬盘克隆。当前云 硬盘服务不支持该功能。
```

## 请求示例

1. 执行 `hcloud EVS CinderCreateVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderCreateVolume --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "OS-SCH-HNT:scheduler_hints": {
      "dedicated_storage_id": "value"
    },
    "volume": {
      "availability_zone": "value",
      "backup_id": "value",
      "consistencygroup_id": "value",
      "count": 1,
      "description": "value",
      "imageRef": "value",
      "metadata": {
        "__system__cmkid": "value",
        "__system__encrypted": "value",
        "hw:passthrough": "value",
        "orderID": "value"
      },
      "multiattach": true,
      "name": "value",
      "size": 1,
      "snapshot_id": "value",
      "source_replica": "value",
      "source_volid": "value",
      "volume_type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EVS CinderCreateVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  volume.id
    string    云硬盘ID。
  volume.links.[N].href
    string    对应的快捷链接。
  volume.links.[N].rel
    string    快捷链接标记名称。
  volume.name
    string    云硬盘名称。
  volume.status
    string    云硬盘状态，具体请参见[云硬盘状态](https://support.huaweicloud.com/api-evs/evs_04_0040.html)。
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
    string    云硬盘所属AZ。
  volume.bootable
    string    是否为启动云硬盘。
    true：表示为启动云硬盘。
    false：表示为非启动云硬盘。
  volume.encrypted
    boolean    当前云硬盘服务不支持该字段。
  volume.created_at
    string    创建云硬盘的时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.description
    string    云硬盘描述。
  volume.volume_type
    string    云硬盘类型。
    
    目前支持"SATA"，"SAS"，"GPSSD"，"SSD"和"ESSD"五种。
    
    - "SATA"为普通IO云硬盘
    - "SAS"为高IO云硬盘
    - "GPSSD"为通用型SSD云硬盘
    - "SSD"为超高IO云硬盘
    - "ESSD"为极速IO云硬盘
  volume.replication_status
    string    预留属性。
  volume.consistencygroup_id
    string    所属一致性组ID。
  volume.source_volid
    string    源云硬盘ID。
    
    当前云硬盘服务不支持该字段。
  volume.snapshot_id
    string    快照ID。
  volume.metadata.__system__cmkid
    string    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    > 说明：
    > 
    > 请求获取密钥ID的方法请参考："[查询密钥列表](https://support.huaweicloud.com/api-dew/dew_02_0017.html)"。
  volume.metadata.__system__encrypted
    string    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    不指定该字段时，云硬盘的加密属性与数据源保持一致，如果不是从数据源创建的场景，则默认不加密。
  volume.metadata.hw:passthrough
    string    * true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    * false表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    * 该字段不存在时，云硬盘默认为VBD类型。
  volume.metadata.orderID
    string    metadata中的表示云硬盘计费类型的字段。
    当该字段有值时，表示该云硬盘的计费类型为包周期计费，否则计费类型为按需计费。
  volume.size
    integer    云硬盘大小，单位为GB。
  volume.user_id
    string    使用云硬盘用户ID。
  volume.updated_at
    string    云硬盘更新时间。
  volume.shareable
    boolean    是否为可共享云硬盘。
    说明：
    该字段已经废弃，请使用multiattach。
  volume.multiattach
    boolean    是否为共享云硬盘。
    true：表示为共享云硬盘。
    false：表示为非共享云硬盘。
  volume.storage_cluster_id
    string    预留属性。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "volume": {
    "attachments": [],
    "availability_zone": "xxx",
    "bootable": "false",
    "consistencygroup_id": null,
    "created_at": "2016-05-25T02:38:40.392463",
    "description": "create for api test",
    "encrypted": false,
    "id": "8dd7c486-8e9f-49fe-bceb-26aa7e312b66",
    "links": [
      {
        "href": "https://volume.localdomain.com:8776/v2/5dd0b0056f3d47b6ab4121667d35621a/volumes/8dd7c486-8e9f-49fe-bceb-26aa7e312b66",
        "rel": "self"
      },
      {
        "href": "https://volume.localdomain.com:8776/5dd0b0056f3d47b6ab4121667d35621a/volumes/8dd7c486-8e9f-49fe-bceb-26aa7e312b66",
        "rel": "bookmark"
      }
    ],
    "metadata": {
      "volume_owner": "openapi"
    },
    "multiattach": false,
    "name": "openapi_vol01",
    "replication_status": "disabled",
    "shareable": false,
    "size": 40,
    "snapshot_id": null,
    "source_volid": null,
    "status": "creating",
    "updated_at": null,
    "user_id": "39f6696ae23740708d0f358a253c2637",
    "volume_type": "SATA"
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
