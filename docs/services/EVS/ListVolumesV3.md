# ListVolumesV3

查询所有云硬盘的详细信息。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/os-vendor-volumes/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    云硬盘所属的AZ信息。
  --changessince
    optional    string    query    扩展属性：云硬盘更新时间，时间格式示例：2016-01-08T09:41:18。该参数仅在管理员操作中有效
  --dedicated_storage_id
    optional    string    query    专属存储池ID，可过滤出该专属存储池下的所有云硬盘，必须精确匹配。
  --dedicated_storage_name
    optional    string    query    专属存储池的名字，可过滤出该专属存储池下的所有云硬盘，支持模糊匹配。
  --id
    optional    string    query    云硬盘ID。
  --ids
    optional    array<string>    query    云硬盘id列表，格式为ids=['id1','id2',...,'idx']，返回“ids”中有效id的云硬盘详情，无效的id会被忽略。
    
    支持查询最多60个id对应的云硬盘详情。
    
    如果“id”和“ids”查询参数同时存在，“id”会被忽略。
  --limit
    optional    integer    query    返回结果个数限制。
    
    最小值1，最大值1000，默认为1000。返回的结果中记录数不超过limit值。
  --marker
    optional    string    query    分页查询的起始资源id，取值为上一页最后一条查询记录的资源id。
  --metadata
    optional    string    query    云硬盘元数据。
  --multiattach
    optional    string    query    是否为共享云硬盘。
    true：表示为共享云硬盘。
    false：表示为非共享云硬盘。
  --name
    optional    string    query    云硬盘名称。最大支持255个字节。
  --offset
    optional    integer    query    偏移量（偏移量为一个大于0小于磁盘总个数的整数，表示查询该偏移量后面的所有的磁盘）。
  --service_type
    optional    string    query    服务类型，仅支持EVS、DSS、DESS。
  --sort_dir
    optional    string    query    降序或升序，默认为“desc”。
    
    desc表示降序。
    asc表示升序。
  --sort_key
    optional    string    query    返回结果按该关键字排序（支持id，status，size，created_at等关键字，默认为“created_at”）。
  --status
    optional    string    query    云硬盘状态，具体请参见 [云硬盘状态](https://support.huaweicloud.com/api-evs/evs_04_0040.html)。
  --volume_type_id
    optional    string    query    云硬盘类型ID。
    
    通过 [查询云硬盘类型列表](https://support.huaweicloud.com/api-evs/evs_04_3035.html) 可以查到，即volume_types参数说明表格中的“id”。
```

## 请求示例

1. 执行 `hcloud EVS ListVolumesV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListVolumesV3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "changessince": "value",
    "dedicated_storage_id": "value",
    "dedicated_storage_name": "value",
    "id": "value",
    "ids": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "metadata": "value",
    "multiattach": "value",
    "name": "value",
    "offset": 1,
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value",
    "volume_type_id": "value"
  }
}
```

```bash
hcloud EVS ListVolumesV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查询到的云硬盘总数量，不受分页影响。
  volumes_links.[N].href
    string    对应的快捷链接。
  volumes_links.[N].rel
    string    快捷链接标记名称。
  volumes.[N].id
    string    云硬盘的ID。
  volumes.[N].links.[N].href
    string    对应的快捷链接。
  volumes.[N].links.[N].rel
    string    快捷链接标记名称。
  volumes.[N].name
    string    云硬盘名称。
  volumes.[N].status
    string    云硬盘状态，请参见[云硬盘状态](https://support.huaweicloud.com/api-evs/evs_04_0040.html)。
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
  volumes.[N].availability_zone
    string    云硬盘所属的AZ信息。
  volumes.[N].os-vol-host-attr:host
    string    预留属性。
  volumes.[N].source_volid
    string    源云硬盘ID，如果是从源云硬盘创建，则有值。
    
    当前云硬盘服务不支持该字段。
  volumes.[N].snapshot_id
    string    快照ID，如果是从快照创建，则有值。
  volumes.[N].description
    string    云硬盘描述。
  volumes.[N].created_at
    string    云硬盘创建时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].os-vol-tenant-attr:tenant_id
    string    云硬盘所属的租户ID。租户ID就是项目ID。
  volumes.[N].volume_image_metadata.{*}
    object    云硬盘镜像的元数据。
    > 说明：
    > 
    > 关于“volume_image_metadata”字段的详细说明，具体请参见："[查询镜像详情](https://support.huaweicloud.com/api-ims/ims_03_0703.html)"。
  volumes.[N].volume_type
    string    云硬盘类型。
    目前支持"SATA"，"SAS"，"GPSSD"，"SSD"，"ESSD"，"GPSSD2","ESSD2"七种。
    
    - "SATA"为普通IO云硬盘
    - "SAS"为高IO云硬盘
    - "GPSSD"为通用型SSD云硬盘
    - "SSD"为超高IO云硬盘
    - "ESSD"为极速IO云硬盘
    - "GPSSD2"为通用型SSD V2云硬盘
    - "ESSD2"为极速型SSD V2云硬盘
  volumes.[N].size
    integer    云硬盘大小，单位为GB。
  volumes.[N].consistencygroup_id
    string    预留属性。
  volumes.[N].bootable
    string    是否为启动云硬盘。
    true：表示为启动云硬盘。
    false：表示为非启动云硬盘。
  volumes.[N].metadata.{*}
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
  volumes.[N].updated_at
    string    云硬盘更新时间。
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].encrypted
    boolean    当前云硬盘服务不支持该字段。
  volumes.[N].replication_status
    string    预留属性。
  volumes.[N].os-volume-replication:extended_status
    string    预留属性。
  volumes.[N].os-vol-mig-status-attr:migstat
    string    预留属性。
  volumes.[N].os-vol-mig-status-attr:name_id
    string    预留属性。
  volumes.[N].shareable
    string    是否为共享云硬盘。true为共享盘，false为普通云硬盘。
    该字段已经废弃，请使用multiattach。
  volumes.[N].user_id
    string    预留属性。
  volumes.[N].service_type
    string    服务类型，结果为EVS、DSS、DESS。
  volumes.[N].multiattach
    boolean    是否为共享云硬盘。
  volumes.[N].dedicated_storage_id
    string    云硬盘所属的专属存储池ID。
  volumes.[N].dedicated_storage_name
    string    云硬盘所属的专属存储池的名称。
  volumes.[N].tags.{*}
    string    云硬盘的标签。
    如果云硬盘有标签，则会有该字段，否则该字段为空。
  volumes.[N].wwn
    string    云硬盘挂载时的唯一标识。
  volumes.[N].enterprise_project_id
    string    云硬盘上绑定的企业项目ID。
    > 说明：
    > 
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见："[企业管理用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0123692049.html)"。
  volumes.[N].serial_number
    string    云硬盘序列号。
    只有SCSI类型的非双活卷才会返回该字段，用于与虚拟机中的盘做对应关系。
  volumes.[N].iops.frozened
    boolean    冻结标签。
  volumes.[N].iops.id
    string    云硬盘iops标识。
  volumes.[N].iops.total_val
    integer    iops大小。
  volumes.[N].throughput.frozened
    boolean    冻结标签。
  volumes.[N].throughput.id
    string    云硬盘吞吐量标识。
  volumes.[N].throughput.total_val
    integer    吞吐量大小。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "volumes": [
    {
      "attachments": [],
      "availability_zone": "xxx",
      "bootable": "false",
      "consistencygroup_id": null,
      "created_at": "2016-05-25T02:42:10.856332",
      "dedicated_storage_id": null,
      "dedicated_storage_name": null,
      "description": null,
      "encrypted": false,
      "id": "b104b8db-170d-441b-897a-3c8ba9c5a214",
      "links": [
        {
          "href": "https://volume.localdomain.com:8776/v3/dd14c6ac581f40059e27f5320b60bf2f/volumes/b104b8db-170d-441b-897a-3c8ba9c5a214",
          "rel": "self"
        },
        {
          "href": "https://volume.localdomain.com:8776/dd14c6ac581f40059e27f5320b60bf2f/volumes/b104b8db-170d-441b-897a-3c8ba9c5a214",
          "rel": "bookmark"
        }
      ],
      "metadata": {
        "__openstack_region_name": "pod01.xxx",
        "quantityGB": "1",
        "volInfoUrl": "fusionstorage://172.30.64.10/0/FEFEEB07D3924CDEA93C612D4E16882D"
      },
      "multiattach": false,
      "name": "zjb_u25_test",
      "os-vol-host-attr:host": "pod01.xxx#SATA",
      "os-vol-mig-status-attr:migstat": null,
      "os-vol-mig-status-attr:name_id": null,
      "os-vol-tenant-attr:tenant_id": "dd14c6ac581f40059e27f5320b60bf2f",
      "os-volume-replication:extended_status": null,
      "replication_status": "disabled",
      "service_type": "EVS",
      "size": 1,
      "snapshot_id": null,
      "source_volid": null,
      "status": "available",
      "updated_at": "2016-05-25T02:42:22.341984",
      "user_id": "b0524e8342084ef5b74f158f78fc3049",
      "volume_image_metadata": {},
      "volume_type": "SATA",
      "wwn": " 688860300000d136fa16f48f05992360"
    }
  ],
  "volumes_links": [
    {
      "href": "https://volume.localdomain.com:8776/v3/dd14c6ac581f40059e27f5320b60bf2f/volumes/detail?limit=1\u0026marker=b104b8db-170d-441b-897a-3c8ba9c5a214",
      "rel": "next"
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
