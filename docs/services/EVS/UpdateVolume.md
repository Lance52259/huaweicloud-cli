# UpdateVolume

更新一个云硬盘的名称和描述。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/cloudvolumes/{{volume_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    云硬盘ID。
  --volume.description
    optional    string    body    新的云硬盘的描述，name和description不能同时为null。最大支持255个字节。
  --volume.name
    optional    string    body    新的云硬盘的名字，name和description不能同时为null。最大支持255个字节。
```

## 请求示例

```bash
hcloud EVS UpdateVolume --cli-profile=profileName --project_id=value --volume_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  attachments.[N].attached_at
    string    挂载的时间信息。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  attachments.[N].attachment_id
    string    挂载信息对应的ID。
  attachments.[N].device
    string    挂载点。
  attachments.[N].host_name
    string    云硬盘挂载到的云服务器对应的物理主机的名称。
  attachments.[N].id
    string    挂载的资源ID。
  attachments.[N].server_id
    string    云硬盘挂载到的云服务器的 ID。
  attachments.[N].volume_id
    string    云硬盘ID。
  availability_zone
    string    云硬盘所属AZ。
  bootable
    string    是否为可启动云硬盘。
  created_at
    string    创建云硬盘的时间。
  id
    string    云硬盘ID。
  links.[N].href
    string    对应的快捷链接。
  links.[N].rel
    string    快捷链接标记名称。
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
  multiattach
    boolean    是否为可共享云硬盘。
  name
    string    云硬盘名称
  os-vol-host-attr:host
    string    预留属性。
  os-vol-tenant-attr:tenant_id
    string    云硬盘所属的项目ID。
  shareable
    string    是否为共享云硬盘。
  size
    integer    云硬盘大小。
  snapshot_id
    string    快照ID。
  source_volid
    string    预留字段。
  status
    string    云硬盘状态。
  volume_image_metadata
    object    云硬盘镜像的元数据。
    > 说明：
    > 
    > 关于“volume_image_metadata”字段的详细说明，具体请参见："[查询镜像详情](https://support.huaweicloud.com/api-ims/ims_03_0703.html)"。
  volume_type
    string    云硬盘类型。
  description
    string    云硬盘描述。
  os-volume-replication:extended_status
    string    预留属性。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "attachments": [
    {
      "attached_at": "2017-05-23T11:27:38.604815",
      "attachment_id": "011a2bdb-a033-4479-845b-50bd8ed7f4d4",
      "device": "/dev/sdf",
      "host_name": null,
      "id": "36ba39af-3579-4e6e-adfc-b764349c0f77",
      "server_id": "c3d3250c-7ce5-42cc-b620-dd2b63d19ca5",
      "volume_id": "36ba39af-3579-4e6e-adfc-b764349c0f77"
    }
  ],
  "availability_zone": "az-dc-1",
  "bootable": "false",
  "created_at": "2017-05-23T09:49:44.481299",
  "description": "new volume",
  "id": "36ba39af-3579-4e6e-adfc-b764349c0f77",
  "links": [
    {
      "href": "https://volume.region.xxx.xxx-tsi.de/v2/3cfb09080bd944d0b4cdd72ef26857bd/volumes/36ba39af-3579-4e6e-adfc-b764349c0f77",
      "rel": "self"
    },
    {
      "href": "https://volume.region.xxx.xxx-tsi.de/3cfb09080bd944d0b4cdd72ef26857bd/volumes/36ba39af-3579-4e6e-adfc-b764349c0f77",
      "rel": "bookmark"
    }
  ],
  "metadata": {
    "attached_mode": "rw",
    "hw:passthrough": "false",
    "policy": "dc71a9c9-b3fa-429d-a070-037682d82d21",
    "readonly": "False"
  },
  "multiattach": false,
  "name": "newVolume",
  "os-vol-host-attr:host": null,
  "os-vol-tenant-attr:tenant_id": null,
  "shareable": false,
  "size": 10,
  "snapshot_id": null,
  "source_volid": null,
  "status": "in-use",
  "volume_image_metadata": null,
  "volume_type": "SATA"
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
