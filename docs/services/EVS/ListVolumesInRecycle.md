# ListVolumesInRecycle

查询回收站中所有云硬盘的详细信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/recycle-bin-volumes/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    **参数解释**
    可用区信息。
    可通过接口[查询所有的可用分区信息](evs_04_2081.xml)获取，也可参考[地区和终端节点](https://console.huaweicloud.com/apiexplorer/#/endpoint)获取。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --limit
    optional    integer    query    **参数解释**
    返回结果个数限制。
    **约束限制**
    不涉及。
    **取值范围**
    1-1000
    **默认取值**
    1000
  --name
    optional    string    query    **参数解释**
    云硬盘名称。
    可通过[查询所有云硬盘详情](evs_04_2006.xml)获取云硬盘名称。
    **约束限制**
    最大支持64个字符。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
  --offset
    optional    integer    query    **参数解释**
    分页查询时的偏移量。
    **约束限制**
    不涉及。
    **取值范围**
    取值为一个大于0小于磁盘总个数的整数。
    **默认取值**
    0
  --service_type
    optional    string    query    **参数解释**
    服务类型。
    **约束限制**
    不涉及。
    **取值范围**
    - EVS：云硬盘。
    - DSS：专属分布式存储服务。
    **默认取值**
    不涉及。
  --status
    optional    string    query    **参数解释**
    云硬盘状态，取值可参考："[云硬盘状态](evs_04_0040.xml)"。
    **约束限制**
    不涉及。
    **取值范围**
    不涉及。
    **默认取值**
    不涉及。
```

## 请求示例

1. 执行 `hcloud EVS ListVolumesInRecycle --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListVolumesInRecycle --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "service_type": "value",
    "status": "value"
  }
}
```

```bash
hcloud EVS ListVolumesInRecycle --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**
    云硬盘总数。
    **取值范围**
    不涉及。
  volumes.[N].id
    string    **参数解释**
    云硬盘ID。
    **取值范围**
    不涉及。
  volumes.[N].name
    string    **参数解释**
    云硬盘名称。
    **取值范围**
    不涉及。
  volumes.[N].description
    string    **参数解释**
    云硬盘描述。
    **取值范围**
    不涉及。
  volumes.[N].status
    string    **参数解释**
    云硬盘状态，具体请参见[云硬盘状态](evs_04_0040.xml)。
    **取值范围**
    不涉及。
  volumes.[N].attachments.[N].attached_at
    string    挂载的时间信息。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].attachments.[N].attachment_id
    string    挂载信息对应的ID。
  volumes.[N].attachments.[N].device
    string    挂载点。
  volumes.[N].attachments.[N].host_name
    string    云硬盘挂载到的云服务器对应的物理主机的名称。
  volumes.[N].attachments.[N].id
    string    挂载的资源ID。
  volumes.[N].attachments.[N].server_id
    string    云硬盘挂载到的云服务器的 ID。
  volumes.[N].attachments.[N].volume_id
    string    云硬盘ID。
  volumes.[N].multiattach
    boolean    **参数解释**
    云硬盘是否共享。
    **取值范围**
    - true：表示为共享云硬盘。
    - false：表示为普通云硬盘。
  volumes.[N].size
    integer    **参数解释**
    云硬盘大小，单位为GiB。
    **取值范围**
    不涉及。
  volumes.[N].metadata.{*}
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
  volumes.[N].bootable
    string    **参数解释**
    云硬盘是否为启动盘。
    **取值范围**
    - true：表示为启动云硬盘。
    - false：表示为非启动云硬盘。
  volumes.[N].tags.{*}
    string    **参数解释**
    云硬盘标签。
    **取值范围**
    不涉及。
  volumes.[N].availability_zone
    string    **参数解释**
    云硬盘所属可用区。
    **取值范围**
    不涉及。
  volumes.[N].created_at
    string    **参数解释**
    云硬盘创建时间。
    **取值范围**
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].service_type
    string    **参数解释**
    云硬盘所属的服务类型。
    **取值范围**
    - EVS：云硬盘。
    - DSS：专属分布式存储服务。
  volumes.[N].updated_at
    string    **参数解释**
    云硬盘信息被更新的时间。
    **取值范围**
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].volume_type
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
  volumes.[N].enterprise_project_id
    string    **参数解释**
    企业项目ID。
    **取值范围**
    不涉及。
  volumes.[N].plan_delete_at
    string    **参数解释**
    预计到期清理的时间。
    **取值范围**
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].pre_deleted_at
    string    **参数解释**
    放入回收站的时间。
    **取值范围**
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].dedicated_storage_id
    string    **参数解释**
    云硬盘所属的专属存储池ID。
    **取值范围**
    不涉及。
  volumes.[N].dedicated_storage_name
    string    **参数解释**
    云硬盘所属的专属存储池的名称。
    **取值范围**
    不涉及。
  volumes.[N].volume_image_metadata.{*}
    object    **参数解释**
    云硬盘镜像的元数据。
    关于“volume_image_metadata”字段的详细说明，具体请参见："[查询镜像详情](https://support.huaweicloud.com/api-ims/ims_03_0703.html)"。
    
    **取值范围**
    不涉及。
  volumes.[N].wwn
    string    **参数解释**
    云硬盘的唯一标识。
    **取值范围**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "volumes": [
    {
      "availability_zone": "az1.dc1",
      "bootable": "false",
      "created_at": "2018-12-11T07:25:15.531000",
      "enterprise_project_id": "0",
      "id": "0482c74b-1f85-4bc9-868c-64caecc16b61",
      "metadata": {},
      "multiattach": false,
      "name": "test",
      "plan_delete_at": "2019-01-18T22:31:58.642000",
      "pre_deleted_at": "2019-01-11T22:31:58.642000",
      "service_type": "EVS",
      "size": 89,
      "status": "restorable",
      "tags": {},
      "updated_at": "2019-01-12T18:01:50.851000",
      "volume_image_metadata": {},
      "volume_type": "SATA"
    }
  ]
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
