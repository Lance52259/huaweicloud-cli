# CinderUpdateVolumeV3

更新云硬盘。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`PUT /v3/{{project_id}}/volumes/{{volume_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID
  --volume.description
    optional    string    body    云硬盘描述。最大支持255个字节。
  --volume.display_description
    optional    string    body    同description，description和 display_description任意指定一个即可 （若两个都指定，则以description为 主）。最大支持255个字节。
  --volume.display_name
    optional    string    body    同name，name和display_name任意指定 一个即可（若两个都指定，则以name为 主）。最大支持255个字节。
  --volume.metadata.{*}
    optional    string    body    云硬盘的元数据。
    
    元数据中的key和value长度不大于255字节
  --volume.name
    optional    string    body    云硬盘名称。最大支持255个字节。
```

## 请求示例

1. 执行 `hcloud EVS CinderUpdateVolumeV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CinderUpdateVolumeV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "volume": {
      "description": "value",
      "display_description": "value",
      "display_name": "value",
      "metadata": {
        "{*}": "value"
      },
      "name": "value"
    }
  },
  "path": {
    "project_id": "value",
    "volume_id": "value"
  }
}
```

```bash
hcloud EVS CinderUpdateVolumeV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    云硬盘ID。
  links.[N].href
    string    对应的快捷链接。
  links.[N].rel
    string    快捷链接标记名称。
  name
    string    云硬盘名称。
  status
    string    云硬盘状态，具体请参见[云硬盘状态](https://support.huaweicloud.com/api-evs/evs_04_0040.html)。
  attachments.[N].attached_at
    string    挂载的时间信息。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  attachments.[N].attachment_id
    string    挂载信息对应的ID。
  attachments.[N].device
    string    挂载点
  attachments.[N].host_name
    string    云硬盘挂载到的云服务器云主机对应 的物理主机的名称。
  attachments.[N].id
    string    挂载的资源ID
  attachments.[N].server_id
    string    云硬盘挂载到的云服务器云主机的 ID。
  attachments.[N].volume_id
    string    云硬盘ID
  availability_zone
    string    云硬盘所属AZ。
  bootable
    string    是否为启动云硬盘。
    true：表示为启动云硬盘。
    false：表示为非启动云硬盘。
  encrypted
    boolean    当前云硬盘服务不支持该字段。
  created_at
    string    创建云硬盘的时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  description
    string    云硬盘描述。
  volume_type
    string    云硬盘类型。
    
    目前支持"SATA"，"SAS"，"GPSSD"，"SSD"和"ESSD"五种。
    
    - "SATA"为普通IO云硬盘
    - "SAS"为高IO云硬盘
    - "GPSSD"为通用型SSD云硬盘
    - "SSD"为超高IO云硬盘
    - "ESSD"为极速IO云硬盘
  replication_status
    string    预留属性。
  consistencygroup_id
    string    所属一致性组ID。
  source_volid
    string    源云硬盘ID。
    
    当前云硬盘服务不支持该字段。
  snapshot_id
    string    快照ID。
  metadata.__system__cmkid
    string    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    > 说明：
    > 
    > 请求获取密钥ID的方法请参考："[查询密钥列表](https://support.huaweicloud.com/api-dew/dew_02_0017.html)"。
  metadata.__system__encrypted
    string    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    不指定该字段时，云硬盘的加密属性与数据源保持一致，如果不是从数据源创建的场景，则默认不加密。
  metadata.hw:passthrough
    string    * true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    * false表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    * 该字段不存在时，云硬盘默认为VBD类型。
  metadata.orderID
    string    metadata中的表示云硬盘计费类型的字段。
    当该字段有值时，表示该云硬盘的计费类型为包周期计费，否则计费类型为按需计费。
  size
    integer    云硬盘大小，单位为GB。
  user_id
    string    使用云硬盘用户ID。
  updated_at
    string    云硬盘更新时间。
  shareable
    boolean    是否为可共享云硬盘。
    说明：
    该字段已经废弃，请使用multiattach。
  multiattach
    boolean    是否为共享云硬盘。
    true：表示为共享云硬盘。
    false：表示为非共享云硬盘。
  storage_cluster_id
    string    预留属性。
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
