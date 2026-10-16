# ListShareTypes

查询文件系统类型和配额

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/sfs-turbo/share-types`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询文件系统类型和配额返回的个数最大值
  --offset
    optional    integer    query    查询文件系统类型和配额返回的偏移量
```

## 请求示例

```bash
hcloud SFSTurbo ListShareTypes --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  share_types.[N].share_type
    string    文件系统类型
  share_types.[N].scenario
    string    文件系统场景
  share_types.[N].attribution.capacity.max
    integer    最大容量
  share_types.[N].attribution.capacity.min
    integer    最小容量
  share_types.[N].attribution.capacity.step
    number    容量梯度
  share_types.[N].attribution.bandwidth.max
    integer    最大带宽
  share_types.[N].attribution.bandwidth.min
    integer    最小带宽
  share_types.[N].attribution.bandwidth.step
    integer    带宽梯度
  share_types.[N].attribution.bandwidth.density
    number    带宽密度
  share_types.[N].attribution.bandwidth.base
    integer    基础带宽
  share_types.[N].attribution.iops.max
    integer    最大iops
  share_types.[N].attribution.iops.min
    integer    最小iops
  share_types.[N].attribution.single_channel_4k_latency.max
    integer    最大值
  share_types.[N].attribution.single_channel_4k_latency.min
    integer    最小值
  share_types.[N].spec_id
    string    文件系统规格ID
  share_types.[N].share_type_usage.capacity.total
    integer    总容量
  share_types.[N].share_type_usage.capacity.usage
    integer    已用容量
  share_types.[N].share_type_usage.bandwidth.total
    integer    总带宽
  share_types.[N].share_type_usage.bandwidth.usage
    integer    已用带宽
  share_types.[N].share_type_usage.quantity.total
    integer    总文件系统数量
  share_types.[N].share_type_usage.quantity.usage
    integer    文件系统已用数量
  share_types.[N].support_period
    boolean    是否支持包周期
  share_types.[N].available_zones.[N].available_zone
    string    可用区
  share_types.[N].available_zones.[N].status
    string    在可用区的状态
  share_types.[N].spec_code
    string    文件系统规格编码
  share_types.[N].storage_media
    string    存储类型
  share_types.[N].features.[N]
    array<string>    实例支持的特性列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "share_types": [
    {
      "attribution": {
        "bandwidth": {
          "base": 0,
          "density": 0,
          "max": 0,
          "min": 0,
          "step": 0
        },
        "capacity": {
          "max": 0,
          "min": 0,
          "step": 0
        },
        "iops": {
          "max": 0,
          "min": 0
        },
        "single_channel_4k_latency": {
          "max": 0,
          "min": 0
        }
      },
      "available_zones": [
        {
          "available_zone": "string",
          "status": "normal"
        }
      ],
      "features": [
        "string"
      ],
      "scenario": "string",
      "share_type": "string",
      "share_type_usage": {
        "bandwidth": {
          "total": 0,
          "usage": 0
        },
        "capacity": {
          "total": 0,
          "usage": 0
        },
        "quantity": {
          "total": 0,
          "usage": 0
        }
      },
      "spec_code": "string",
      "spec_id": "string",
      "storage_media": "HDD",
      "support_period": true
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "SFS.TURBO.0001",
  "errMsg": "parameter error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
