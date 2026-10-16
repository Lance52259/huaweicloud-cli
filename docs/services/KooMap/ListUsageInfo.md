# ListUsageInfo

您可以查询时空专属存储服务或卫星影像生产服务的用量统计。
- 时空专属存储服务：统计导入的原始影像、矢量数据、生产资料和成果影像存储总量。
- 卫星影像生产服务：统计L2、L3、L4、L5等级的成果影像存储用量、成功处理的次数。

- 云服务：KooMap（KooMap）
- 接口版本：v1
- 请求方式：`GET /v1/kmp-control/usages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --usage_type
    required    string    query    查询的用量类型。
    - DATA：时空专属存储服务占用空间大小。
    - TASK：成功处理的成果影像数据大小以及成功处理任务次数。
  --limit
    optional    integer    query    分页大小。
  --offset
    optional    integer    query    偏移量，表示从第几条记录开始查询。
```

## 请求示例

```bash
hcloud KooMap ListUsageInfo --cli-profile=profileName --usage_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].usage_measure_name
    string    用量度量名称，通常与KooMap的计费项保持一致。当前支持以下用量度量名称：
    - 时空专属存储
    - 基础处理：色彩增强与粗纠正L2
    - 基础处理：色彩增强与精纠正L3
    - 基础处理：正射纠正L4
    - 基础处理：影像镶嵌L5
  data.[N].usage_unit_type
    string    用量单位类型，表示单条用量单位所对应的类型。
     - 该值为“VOLUME”时表示用量单位是存储量。
     - 该值为“TIME”时表示用量单位是次数。
  data.[N].usage_type
    string    用量类型。
    - 该值为“DATA”时表示时空专属存储服务对应的用量。
    - 该值为“TASK”时表示处理任务服务对应的用量。
  data.[N].domain_id
    string    用量所属租户ID，为32位UUID。
  data.[N].usage_subtype
    string    用量子类型，用于区分同一用量类型下的多个子用量，目前usage_type为“TASK”时才需要设置该值。
    - L2：L2等级生产服务
    - L3：L3等级生产服务
    - L4：L4等级生产服务
    - L5：L5等级生产服务
  data.[N].usage
    number    租户当前的使用量数值。
  data.[N].capacity
    number    租户购买的套餐总量值，按需使用取值为0。
  data.[N].unit
    string    用量的计量单位。
    - 当用量单位类型为“VOLUME”时，单位为存储量相关的单位，如：GB。
    - 当用量单位类型为“TIME”时，单位为“次”。
  data.[N].created_time
    string    用量记录的创建时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  data.[N].update_time
    string    用量记录的更新时间。格式为UTC标准时间：yyyy-MM-dd'T'HH:mm:ss'Z'。
  page.offset
    integer    偏移量，表示从第几条数据开始查询。
  page.limit
    integer    每页包含的查询记录数量。
  page.total
    integer    符合查询条件的记录总数。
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
      "usage_subtype": null,
      "usage_type": "DATA",
      "usage_unit_type": "VOLUME"
    }
  ],
  "page": {
    "limit": 10,
    "offset": 0,
    "total": 1
  }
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
