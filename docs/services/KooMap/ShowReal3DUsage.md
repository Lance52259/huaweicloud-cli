# ShowReal3DUsage

您可以查询实景三维生产服务时空专属存储或影像建模的用量统计。
- 时空专属存储：统计导入的原始影像、生产资料和成果影像存储总量（单位为“GB”）。
- 影像建模用量：统计成功建模的倾斜影像的像素点数量（单位为“GP”，即十亿像素）、成功建模的次数。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/real3d/usages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --usage_type
    required    string    query    查询的用量类型。
    
    - DATA：时空专属存储占用空间大小。
    - REAL3D：统计实景三维生产服务完成的建模的倾斜影像的像素点数量（单位为“GP”，即十亿像素）以及次数。
```

## 请求示例

```bash
hcloud KooMap ShowReal3DUsage --cli-profile=profileName --usage_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].usage_measure_name
    string    用量度量名称，通常与KooMap的计费项保持一致。当前支持以下用量度量名称：
    - 时空专属存储
    - 实景三维生产服务基础版
    - 实景三维生产服务专业版
  data.[N].usage_type
    string    用量类型。
    - 该值为“DATA”时表示时空专属存储对应的用量消耗。
    - 该值为“REAL3D”时表示处理三维建模任务对应的用量消耗。
  data.[N].domain_id
    string    用量所属租户ID，为32位UUID。
  data.[N].usage_subtype
    string    用量子类型，用于区分同一用量类型下的多个子用量，目前usage_type为“REAL3D”时才需要设置该值。
    - REAL3D_BASIC：实景三维生产服务基础版用量
    - REAL3D_PRO：实景三维生产服务专业版用量
  data.[N].usage
    number    租户当前的使用量数值。
  data.[N].capacity
    number    租户购买的套餐总量值，按需使用取值为0。
  data.[N].usage_unit_type
    string    用量的计量单位类型。
    - “VOLUME”：容量。
    - “NUMBER”：数量。
    - “COUNT”：次数。
  data.[N].unit
    string    用量的计量单位。
    - 当用量单位类型为“VOLUME”时，单位为存储量相关的单位，如：GB。
    - 当用量单位类型为“NUMBER”时，单位为十亿像素点，“GP”。
    - 当用量单位类型为“COUNT”时，单位为“次”。
  data.[N].created_time
    string    用量记录的创建时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  data.[N].update_time
    string    用量记录的更新时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "capacity": 0,
      "created_time": "2022-10-27T13:12:56Z",
      "domain_id": "abc123c55c3c4526b2ed7a0213bc9xxx",
      "unit": "GB",
      "update_time": "2022-10-27T13:12:56Z",
      "usage": 0,
      "usage_measure_name": "时空专属存储",
      "usage_subtype": "REAL3D_BASIC",
      "usage_type": "DATA",
      "usage_unit_type": "VOLUME"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
