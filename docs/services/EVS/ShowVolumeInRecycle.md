# ShowVolumeInRecycle

查询回收站中单个云硬盘的详细信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/recycle-bin-volumes/{{volume_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume_id
    required    string    path    **参数解释**
    云硬盘ID。
    可通过[查询所有云硬盘详情](evs_04_2006.xml)获取云硬盘ID。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

```bash
hcloud EVS ShowVolumeInRecycle --cli-profile=profileName --project_id=value --volume_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  volume.id
    string    **参数解释**
    云硬盘ID。
    **取值范围**
    不涉及。
  volume.name
    string    **参数解释**
    云硬盘名称。
    **取值范围**
    不涉及。
  volume.description
    string    **参数解释**
    云硬盘描述。
    **取值范围**
    不涉及。
  volume.status
    string    **参数解释**
    云硬盘状态，具体请参见[云硬盘状态](evs_04_0040.xml)。
    **取值范围**
    不涉及。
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
  volume.multiattach
    boolean    **参数解释**
    云硬盘是否共享。
    **取值范围**
    - true：表示为共享云硬盘。
    - false：表示为普通云硬盘。
  volume.size
    integer    **参数解释**
    云硬盘大小，单位为GiB。
    **取值范围**
    不涉及。
  volume.metadata.{*}
    object    **参数解释**
    云硬盘的metadata信息 ，调用方可以添加或删除metadata信息。
    **取值范围**
    当前部分key在EVS服务中有业务场景含义，这部分key的描述如下：
    - __system__cmkid
    
      metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
    
      请求获取密钥ID的方法请参考："[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)"。
      
    
    
    - __system__encrypted
    
      metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    
      不指定该字段时，云硬盘的加密属性与数据源保持一致，如果不是从数据源创建的场景，则默认不加密。
    
    
    - hw:passthrough
    
      - true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    
      - false表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    
      - 该字段不存在时，云硬盘默认为VBD类型。
  volume.bootable
    string    **参数解释**
    云硬盘是否为启动盘。
    **取值范围**
    - true：表示为启动云硬盘。
    - false：表示为非启动云硬盘。
  volume.tags.{*}
    string    **参数解释**
    云硬盘标签。
    **取值范围**
    不涉及。
  volume.availability_zone
    string    **参数解释**
    云硬盘所属可用区。
    **取值范围**
    不涉及。
  volume.created_at
    string    **参数解释**
    云硬盘创建时间。
    **取值范围**
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.service_type
    string    **参数解释**
    云硬盘所属的服务类型。
    **取值范围**
    - EVS：云硬盘。
    - DSS：专属分布式存储服务。
  volume.updated_at
    string    **参数解释**
    云硬盘信息被更新的时间。
    **取值范围**
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.volume_type
    string    **参数解释**
    云硬盘类型。
    **取值范围**
    目前支持"SATA"，"SAS"，"GPSSD"，"SSD"，"ESSD"，"GPSSD2"，"ESSD2"七种。
    
    
    - "SATA"为普通IO云硬盘(已售罄)
    - "SAS"为高IO云硬盘
    - "GPSSD"为通用型SSD云硬盘
    - "SSD"为超高IO云硬盘
    - "ESSD"为极速型SSD云硬盘
    - "GPSSD2"为通用型SSD V2云硬盘
    - "ESSD2"为极速型SSD V2云硬盘
  volume.enterprise_project_id
    string    **参数解释**
    企业项目ID。
    **取值范围**
    不涉及。
  volume.plan_delete_at
    string    **参数解释**
    预计到期清理的时间。
    **取值范围**
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.pre_deleted_at
    string    **参数解释**
    放入回收站的时间。
    **取值范围**
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volume.dedicated_storage_id
    string    **参数解释**
    云硬盘所属的专属存储池ID。
    **取值范围**
    不涉及。
  volume.dedicated_storage_name
    string    **参数解释**
    云硬盘所属的专属存储池的名称。
    **取值范围**
    不涉及。
  volume.volume_image_metadata.{*}
    object    **参数解释**
    云硬盘镜像的元数据。
    关于“volume_image_metadata”字段的详细说明，具体请参见："[查询镜像详情](https://support.huaweicloud.com/api-ims/ims_03_0703.html)"。
    
    **取值范围**
    不涉及。
  volume.wwn
    string    **参数解释**
    云硬盘的唯一标识。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "volume": {
    "availability_zone": "AZ2",
    "bootable": "false",
    "created_at": "2019-01-15T01:48:07.432000",
    "enterprise_project_id": "0",
    "id": "552f3de0-5a22-49a6-9e99-18b1e9cd6b71",
    "metadata": {
      "hw:passthrough": "true",
      "readonly": "False"
    },
    "multiattach": false,
    "name": "IaaS_Universal_Tenant_Basic_Computing_BMS_503_0",
    "plan_delete_at": "2019-01-22T01:54:30.255000",
    "pre_deleted_at": "2019-01-15T01:54:30.255000",
    "service_type": "EVS",
    "size": 10,
    "status": "restorable",
    "tags": {},
    "updated_at": "2019-01-15T01:54:35.369000",
    "volume_image_metadata": {},
    "volume_type": "SATA",
    "wwn": "6888603000026e18fa16988434130925"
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
