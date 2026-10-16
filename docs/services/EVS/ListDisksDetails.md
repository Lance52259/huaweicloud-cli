# ListDisksDetails

分类查询所有云硬盘详情。
注意：
该接口已废弃，请使用性能更佳的接口

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/os-vendor-volumes/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    query    AZ信息
  --changessince
    optional    string    query    扩展属性：云硬盘更新时间，时间格式示例：2016-01-08T09:41:18。该参数仅在管理员操作中有效。
  --dedicated_storage_id
    optional    string    query    专属存储池ID，可过滤出该专属存储池下的所有云硬盘，必须精确匹配
  --dedicated_storage_name
    optional    string    query    专属存储池的名字，可过滤出该专属存储池下的所有云硬盘，支持模糊匹配
  --id
    optional    string    query    云硬盘id。
  --ids
    optional    array<string>    query    云硬盘id列表，格式为ids=['id1','id2',...,'idx']，返回“ids”中有效id的云硬盘详情，无效的id会被忽略。支持查询最多60个id对应的云硬盘详情。如果“id”和“ids”查询参数同时存在，“id”会被忽略
  --limit
    optional    integer    query    返回结果个数限制，取值为大于0的整数。默认值为1000。
  --marker
    optional    string    query    取值为上一页数据的最后一条记录的id，返回值为该项后面的项
  --metadata
    optional    string    query    云硬盘元数据
  --multiattach
    optional    boolean    query    是否为可共享云硬盘
  --name
    optional    string    query    云硬盘名称
  --offset
    optional    integer    query    偏移量（偏移量为一个大于0小于磁盘总个数的整数，表示查询该偏移量后面的所有的卷）
  --service_type
    optional    string    query    服务类型，仅支持EVS、DSS、DESS。服务类型，仅支持EVS、DSS
  --sort_dir
    optional    string    query    降序或升序(默认为“desc”)。
  --sort_key
    optional    string    query    返回结果按该关键字排序（支持id，status，size，created_at等关键字，默认为“created_at”）
  --status
    optional    string    query    云硬盘状态
  --volume_type_id
    optional    string    query    云硬盘类型id
```

## 请求示例

1. 执行 `hcloud EVS ListDisksDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS ListDisksDetails --skeleton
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
    "multiattach": true,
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
hcloud EVS ListDisksDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    查询到的云硬盘总数量
  volumes.[N].attachments.[N].attached_at
    string    挂载的时间信息。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].attachments.[N].attachment_id
    string    挂载信息对应的ID。
  volumes.[N].attachments.[N].device
    string    挂载点
  volumes.[N].attachments.[N].host_name
    string    云硬盘挂载到的云服务器云主机对应 的物理主机的名称。
  volumes.[N].attachments.[N].id
    string    挂载的资源ID
  volumes.[N].attachments.[N].server_id
    string    云硬盘挂载到的云服务器云主机的 ID。
  volumes.[N].attachments.[N].volume_id
    string    云硬盘ID
  volumes.[N].availability_zone
    string    云硬盘所属的AZ信息。
  volumes.[N].bootable
    string    是否为可启动云硬盘。
  volumes.[N].consistencygroup_id
    string    所属一致性组ID。
  volumes.[N].count
    string    已查询出的云硬盘列表中云硬盘的 数量
  volumes.[N].created_at
    string    云硬盘创建时间。
    
    时间格式：UTC YYYY-MM-DDTHH:MM:SS.XXXXXX
  volumes.[N].dedicated_storage_id
    string    云硬盘所属的专属存储池ID
  volumes.[N].dedicated_storage_name
    string    云硬盘所属的专属存储池的名称
  volumes.[N].description
    string    云硬盘描述。
  volumes.[N].encrypted
    boolean    是否为加密云硬盘。
  volumes.[N].enterprise_project_id
    string    云硬盘上绑定的企业项目ID。 当前云硬盘服务不支持该字段
  volumes.[N].id
    string    云硬盘ID。
  volumes.[N].links.[N].href
    string    对应的快捷链接。
  volumes.[N].links.[N].rel
    string    快捷链接标记名称。
  volumes.[N].metadata.__system__cmkid
    string    metadata中的加密cmkid字段，与__system__encrypted配合表示需要加密，cmkid长度固定为36个字节。
  volumes.[N].metadata.__system__encrypted
    string    metadata中的表示加密功能的字段，0代表不加密，1代表加密。
    该字段不存在时，云硬盘默认为不加密。
  volumes.[N].metadata.full_clone
    string    从快照创建云硬盘时，字段的值为0表示使用link克隆方式。
  volumes.[N].metadata.hw:passthrough
    string    metadata中的表示云硬盘设备类型的字段。
    - true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    - false表示云硬盘的设备类型为VBD类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    - 该字段不存在时，云硬盘默认为VBD类型。
  volumes.[N].multiattach
    boolean    创建共享云硬盘的信息
  volumes.[N].name
    string    云硬盘名称。
  volumes.[N].os-vendor-extended:lock_check_endpoint
    string    检查锁是否有效的回调链接
  volumes.[N].os-vendor-extended:lock_scene
    string    云硬盘的加锁类型
  volumes.[N].os-vendor-extended:lock_source_id
    string    云硬盘的锁归属的资源ID
  volumes.[N].os-vendor-extended:lock_source_service
    string    云硬盘的锁归属的服务类型
  volumes.[N].os-vol-host-attr:host
    string    云硬盘所在的主机
  volumes.[N].os-vol-mig-status-attr:migstat
    string    预留属性
  volumes.[N].os-vol-mig-status-attr:name_id
    string    预留属性
  volumes.[N].os-vol-tenant-attr:tenant_id
    string    云硬盘所属的租户ID
  volumes.[N].os-volume-replication:driver_data
    string    预留属性
  volumes.[N].os-volume-replication:extended_status
    string    预留属性
  volumes.[N].replication_status
    string    预留属性
  volumes.[N].service_type
    string    服务类型，结果为EVS、DSS、 DESS。 服务类型，结果为EVS、DSS
  volumes.[N].shareable
    string    是否为可共享云硬盘。
  volumes.[N].size
    integer    云硬盘大小。
  volumes.[N].snapshot_id
    string    快照ID。
  volumes.[N].source_volid
    string    源云硬盘ID。
  volumes.[N].status
    string    云硬盘状态，请参见 [云硬盘状态](https://support.huaweicloud.com/api-evs/evs_04_0040.html)。
  volumes.[N].tags
    object    云硬盘的标签。
    
    如果云硬盘有标签，则会有该字段，否则该字段为空。
  volumes.[N].updated_at
    string    云硬盘更新时间。
  volumes.[N].user_id
    string    预留属性
  volumes.[N].volume_image_metadata
    object    如果云硬盘是从镜像创建的则会有该字段，否则该字段为空。
    说明：
    关于“volume_image_metadata”字段的详细说明，具体请参见[查询镜像详情（OpenStack原生）](https://support.huaweicloud.com/api-ims/ims_03_0703.html)。
  volumes.[N].volume_type
    string    云硬盘类型。
    
    目前支持"SATA"，"SAS"，"GPSSD"和"SSD"四种。
    
    - "SATA"为普通IO云硬盘
    - "SAS"为高IO云硬盘
    - "GPSSD"为通用型SSD云硬盘
    - "SSD"为超高IO云硬盘
  volumes.[N].wwn
    string    云硬盘挂载时的唯一标识
  volumes_links.[N].href
    string    对应的快捷链接。
  volumes_links.[N].rel
    string    快捷链接标记名称。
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
          "href": "https://volume.localdomain.com:8776/v2/dd14c6ac581f40059e27f5320b60bf2f/volumes/b104b8db-170d-441b-897a-3c8ba9c5a214",
          "rel": "self"
        },
        {
          "href": "https://volume.localdomain.com:8776/dd14c6ac581f40059e27f5320b60bf2f/volumes/b104b8db-170d-441b-897a-3c8ba9c5a214",
          "rel": "bookmark"
        }
      ],
      "metadata": {
        "__openstack_region_name": "pod01.xxx",
        "a": "b",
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
      "href": "https://volume.localdomain.com:8776/v2/dd14c6ac581f40059e27f5320b60bf2f/volumes/detail?limit=1\u0026marker=b104b8db-170d-441b-897a-3c8ba9c5a214",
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
