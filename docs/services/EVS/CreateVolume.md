# CreateVolume

创建按需或包周期云硬盘。
在创建包周期云硬盘的场景下：
- 如果您需要查看订单可用的优惠券，请参考"[查询订单可用优惠券](https://support.huaweicloud.com/api-oce/zh-cn_topic_0092953630.html)"。
- 如果您需要支付订单，请参考"[支付包周期产品订单](https://support.huaweicloud.com/api-oce/zh-cn_topic_0075746561.html)"。
- 如果您需要查询订单的资源开通详情，请参考"[查询订单的资源开通详情](https://support.huaweicloud.com/api-oce/api_order_00001.html)"。
- 如果您需要退订该包周期资源，请参考“[退订包周期资源](https://support.huaweicloud.com/api-oce/zh-cn_topic_0082522030.html)”。

- 云服务：EVS（EVS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/cloudvolumes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Client-Token
    optional    string    header    请求的幂等标识。
  --volume.availability_zone
    required    string    body    指定要创建云硬盘的可用区。
    获取方法请参见"[获取可用区](https://apiexplorer.developer.huaweicloud.com/apiexplorer/sdk?product=EVS&api=CinderListAvailabilityZones)"。
  --volume.size
    required    integer    body    云硬盘大小，单位为GB，其限制如下：
    系统盘：1GB-1024GB
    数据盘：10GB-32768GB
    创建空白云硬盘和从 镜像/快照 创建云硬盘时，size为必选，且云硬盘大小不能小于 镜像/快照 大小。
    从备份创建云硬盘时，size为可选，不指定size时，云硬盘大小和备份大小一致。
  --volume.volume_type
    required    string    body    云硬盘类型。
    
    目前支持"SATA"，"SAS"，"GPSSD"，"SSD"，"ESSD"，"GPSSD2"和"ESSD2"七种。
    
    - "SATA"为普通IO云硬盘(已售罄)
    - "SAS"为高IO云硬盘
    - "GPSSD"为通用型SSD云硬盘
    - "SSD"为超高IO云硬盘
    - "ESSD"为极速IO云硬盘
    - "GPSSD2"为通用型SSD V2云硬盘
    - "ESSD2"为极速型SSD V2云硬盘
    当指定的云硬盘类型在avaliability_zone内不存在时，则创建云硬盘失败。
    
    说明：
    从快照创建云硬盘时，volume_type字段必须和快照源云硬盘保持一致。
    了解不同磁盘类型的详细信息，请参见 [磁盘类型及性能介绍](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
    获取region可用的卷类型，请参见[查询云硬盘类型列表](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=EVS&api=CinderListVolumeTypes)
  --OS-SCH-HNT:scheduler_hints.dedicated_storage_id
    optional    string    body    指定专属存储池ID，表示将云硬盘创建在该ID对应的存储池中。
  --bssParam.chargingMode
    optional    string    body    功能说明：计费模式。默认值为postPaid。
    取值范围：
    * prePaid：包年包月
    * postPaid：按需
  --bssParam.cloudServiceConsoleURL
    optional    string    body    订购订单支付完成后，客户可以通过此URL跳转到云服务Console页面查看信息。
  --bssParam.isAutoPay
    optional    string    body    功能说明：是否立即支付。chargingMode为PrePaid时该参数会生效。默认值为false。
    取值范围：
    * true：立即支付，从帐户余额中自动扣费
    * false：不立即支付，创建订单暂不支付
  --bssParam.isAutoRenew
    optional    string    body    功能说明：是否自动续订。chargingMode为prePaid时该参数会生效。默认值为false。
    取值范围：
    * true：自动续订，自动续订周期与订购周期相同
    * false：不自动续订
  --bssParam.periodNum
    optional    integer    body    功能说明：订购周期数，chargingMode为prePaid时该参数会生效，并且该参数为为必选。
    取值范围：
    * periodType为month时，为[1-9]
    * periodType为year时，为[1-1]
  --bssParam.periodType
    optional    string    body    功能说明：订购周期单位。chargingMode为prePaid时该参数会生效，并且该参数为必选。
    取值范围：
    * month：月
    * year：年
  --server_id
    optional    string    body    创建云硬盘并挂载到目标虚拟机。
    创建的云硬盘的计费模式会与虚拟机的计费模式保持一致。
    目前只支持ECS服务的虚拟机，暂不支持BMS的裸金属服务器。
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
    optional    string    body    镜像ID，指定该参数表示创建云硬盘方式为从镜像创建云硬盘。
  --volume.iops
    optional    integer    body    给云硬盘配置iops，购买GPSSD2、ESSD2类型的云硬盘时必填，其他类型不能设置。
    
    说明：
    1、了解GPSSD2、ESSD2类型的iops大小范围，请参见 [云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
    2、只支持按需计费。
  --volume.metadata.{*}
    optional    string    body    创建云硬盘的metadata信息  
     
    可选参数如下:   
    [\_\_system\_\_cmkid]  
    metadata中的加密cmkid字段，与\_\_system\_\_encrypted配合表示需要加密，cmkid长度固定为36个字节。
    > 说明：
    > 
    > 请求获取密钥ID的方法请参考："[查询密钥列表](https://support.huaweicloud.com/api-dew/ListKeys.html)"。 
    
    [\_\_system\_\_encrypted]  
    metadata中的表示加密功能的字段,0代表不加密,1代表加密。不指定该字段时,云硬盘的加密属性与数据源保持一致,如果不是从数据源创建的场景,则默认不加密。  
    
    [full_clone]  
    从快照创建云硬盘时，如需使用link克隆方式，请指定该字段的值为0。  
    
    [hw:passthrough]  
    
    * true表示云硬盘的设备类型为SCSI类型，即允许ECS操作系统直接访问底层存储介质。支持SCSI锁命令。  
    * false表示云硬盘的设备类型为VBD (虚拟块存储设备 , Virtual Block Device)类型，即为默认类型，VBD只能支持简单的SCSI读写命令。  
    * 该字段不存在时，云硬盘默认为VBD类型。  
    
    [create\_for\_volume\_id]
    
    * true表示接口响应中会通过volume_ids字段返回本次创建的云硬盘ID。
    * false表示接口响应中不会返回本次创建的云硬盘ID。
    
    该字段不存在时，默认为false。
  --volume.multiattach
    optional    boolean    body    是否为共享云硬盘。true为共享盘，false为普通云硬盘。
  --volume.name
    optional    string    body    云硬盘名称。
    如果为创建单个云硬盘，name为云硬盘名称。最大支持255个字节。
    创建的云硬盘数量（count字段对应的值）大于1时，为区分不同云硬盘，创建过程中系统会自动在名称后加“-0000”的类似标记。例如：volume-0001、volume-0002。最大支持250个字节。
  --volume.snapshot_id
    optional    string    body    快照ID，指定该参数表示创建云硬盘方式为从快照创建云硬盘
  --volume.tags.{*}
    optional    string    body    云硬盘标签信息。
  --volume.throughput
    optional    integer    body    给云硬盘配置吞吐量，单位是MiB/s，购买GPSSD2类型云盘时必填，其他类型不能设置。
    
    说明：
    1、了解GPSSD2类型的吞吐量大小范围，请参见 [云硬盘类型及性能介绍里面的云硬盘性能数据表](https://support.huaweicloud.com/productdesc-evs/zh-cn_topic_0044524691.html)。
    2、只支持按需计费。
```

## 请求示例

1. 执行 `hcloud EVS CreateVolume --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EVS CreateVolume --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "OS-SCH-HNT:scheduler_hints": {
      "dedicated_storage_id": "value"
    },
    "bssParam": {
      "chargingMode": "value",
      "cloudServiceConsoleURL": "value",
      "isAutoPay": "value",
      "isAutoRenew": "value",
      "periodNum": 1,
      "periodType": "value"
    },
    "server_id": "value",
    "volume": {
      "availability_zone": "value",
      "backup_id": "value",
      "count": 1,
      "description": "value",
      "enterprise_project_id": "value",
      "imageRef": "value",
      "iops": 1,
      "metadata": {
        "{*}": "value"
      },
      "multiattach": true,
      "name": "value",
      "size": 1,
      "snapshot_id": "value",
      "tags": {
        "{*}": "value"
      },
      "throughput": 1,
      "volume_type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud EVS CreateVolume --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID，云硬盘为按需计费时返回该参数。
    > 说明：
    > 
    > 如果需要查询job的状态，请参考："[查询job的状态](https://support.huaweicloud.com/api-evs/evs_04_0054.html)"。
  order_id
    string    订单ID，云硬盘为包周期计费时返回该参数。
    > 说明：
    > 直接在包周期云服务器上新增云硬盘，系统会自动将云硬盘挂载到包周期云服务器上。该情形下也会返回该参数。 
    > - 如果您需要支付订单，请参考："[支付包周期产品订单](https://support.huaweicloud.com/api-oce/zh-cn_topic_0075746561.html)"。
  volume_ids.[N]
    array<string>    待创建的云硬盘ID列表。
    > 说明：
    > 通过云硬盘ID查询云硬盘详情 ，若返回404 可能云硬盘正在创建中或者已经创建失败。
    > 通过JobId查询云硬盘创建任务是否完成[查询job的状态](https://support.huaweicloud.com/api-evs/evs_04_0054.html)。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b",
  "volume_ids": [
    "e1fa3e72-8c92-4871-9152-bf66fef0afe9"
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
