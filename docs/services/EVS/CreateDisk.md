# CreateDisk

创建一个或多个云硬盘。由于兼容性原因导致存在该接口，目前已经废弃。请使用性能更佳的接口。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudvolumes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --volume.availability_zone
    required    string    body    指定要创建云硬盘的所属AZ，若指定的AZ不存在，则创建云硬盘失败。
  --volume.size
    required    integer    body    云硬盘大小，单位为GB，其限制如下：
    系统盘：1GB-1024GB
    数据盘：10GB-32768GB
    创建空白云硬盘和从 镜像/快照 创建云硬盘时，size为必选，且云硬盘大小不能小于 镜像/快照 大小。
    从备份创建云硬盘时，size为可选，不指定size时，云硬盘大小和备份大小一致。
  --volume.volume_type
    required    string    body    云硬盘类型。
    目前支持“SSD”，“SAS”，“SATA”，“co-p1”和“uh-l1”五种，其中“co-p1”为高IO (性能优化Ⅰ型)云硬盘，“uh-l1”为超高IO (时延优化)云硬盘。“co-p1”和“uh-l1”两种类型的云硬盘仅支持挂载到HPC云服务器和SAP HANA云服务器。
    目前支持“SSD”，“SAS”和“SATA”三种。
    目前支持“SATA”和“SSD”。
    目前支持“SSD”，“SATA”，“co-p1”和“uh-l1”，其中“co-p1”为高IO (性能优化Ⅰ型)云硬盘，“uh-l1”为超高IO (时延优化)云硬盘。“co-p1”和“uh-l1”两种类型的云硬盘仅支持挂载到HPC云服务器和SAP HANA云服务器。
    当指定的云硬盘类型在avaliability_zone内不存在时，则创建云硬盘失败。
    
    从备份创建云硬盘时：
    备份的云硬盘类型为“SSD”，“SAS”，“SATA”时，您创建的云硬盘可以为这三种云硬盘类型中的任意一种。
    备份的云硬盘类型为“co-p1”或“uh-l1”时，您创建的云硬盘可以为这两种云硬盘类型中的任意一种。
    从快照创建云硬盘时，volume_type字段必须和快照源云硬盘保持一致。
  --volume.backup_id
    optional    string    body    备份ID，从备份创建云硬盘时为必选。
  --volume.count
    optional    integer    body    批量创云硬盘的个数。如果无该参数，表明只创建1个云硬盘，目前最多支持批量创建100个。
    从备份创建云硬盘时，不支持批量创建，数量只能为“1”。
    
    如果发送请求时，将参数值设置为小数，则默认取小数点前的整数。
  --volume.description
    optional    string    body    云硬盘的描述。最大支持255个字节。
  --volume.enterprise_project_id
    optional    string    body    企业项目ID。创建云硬盘时，给云硬盘绑定企业项目ID。
  --volume.imageRef
    optional    string    body    I镜像ID，指定该参数表示创建云硬盘方式为从镜像创建云硬盘。
  --volume.metadata.{*}
    optional    string    body    创建云硬盘的metadata信息  
    可选参数如下:   
    metadata中的加密cmkid字段，与\_\_system\_\_encrypted配合表示需要加密，cmkid长度固定为36个字节。
    > 说明：
    > 
    > 请求获取密钥ID的方法请参考："[查询密钥列表](https://support.huaweicloud.com/api-dew/dew_02_0017.html)"。 
    
    \_\_system\_\_encrypted:  metadata中的表示加密功能的字段,0代表不加密,1代表加密。不指定该字段时,云硬盘的加密属性与数据源保持一致,如果不是从数据源创建的场景,则默认不加密。  
    
    full_clone: 从快照创建云硬盘时，如需使用link克隆方式，请指定该字段的值为0。  
    
    hw:passthrough:	 
    * true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。
    * false表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，即为默认类型，VBD只能支持简单的SCSI读写命令。
    * 该字段不存在时，云硬盘默认为VBD类型。
  --volume.multiattach
    optional    boolean    body    创建共享云硬盘的信息。
  --volume.name
    optional    string    body    云硬盘名称。
    如果为创建单个云硬盘，name为云硬盘名称。最大支持255个字节。
    创建的云硬盘数量（count字段对应的值）大于1时，为区分不同云硬盘，创建过程中系统会自动在名称后加“-0000”的类似标记。例如：volume-0001、volume-0002。最大支持250个字节。
  --volume.shareable
    optional    string    body    是否为共享云硬盘。true为共享盘，false为普通云硬盘。
    该字段已经废弃，请使用multiattach。
  --volume.snapshot_id
    optional    string    body    快照ID，指定该参数表示创建云硬盘方式为从快照创建云硬盘
  --volume.tags.{*}
    optional    string    body    创建云硬盘的时候，给云硬盘绑定标签。
    单个云硬盘最多可以创建10个标签。
    标签的key需要唯一。重复的key会做去重操作，即如果有重复的key，最终只保留一个作为有效的标签。
    标签的key：String类型，最大长度36个字符。
    由英文字母、数字、下划线、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
    标签的value：String类型，最大长度43个字符，可以为空字符串。
    由英文字母、数字、下划线、点、中划线、UNICODE字符（\u4E00-\u9FFF）组成。
```

## 请求示例

1. 执行 `hcloud EVS CreateDisk --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CreateDisk --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "volume": {
      "availability_zone": "value",
      "backup_id": "value",
      "count": 1,
      "description": "value",
      "enterprise_project_id": "value",
      "imageRef": "value",
      "metadata": {
        "{*}": "value"
      },
      "multiattach": true,
      "name": "value",
      "shareable": "value",
      "size": 1,
      "snapshot_id": "value",
      "tags": {
        "{*}": "value"
      },
      "volume_type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EVS CreateDisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    -
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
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
