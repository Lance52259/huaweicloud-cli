# BatchListMetricData

批量查询指定时间范围内指定指标的指定粒度的监控数据，目前最多支持500指标的批量查询。接口会按预估点数3000自适应查询起始时间，规则为"指标数量*(to-from)/监控周期<=3000"，若超出阈值，会自动调整from以满足规则。比如原始数据按1min点周期预估，查询500指标超过6min范围的数据，查询起始时间会自动调整from=to-6min。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/batch-query-metric-data`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --filter
    required    string    body    数据聚合方式。  支持的值为max, min, average, sum, variance；max为最大值，min为最小值，average为平均值，sum为和，variance为方差值。
  --from
    required    integer    body    查询数据起始时间，UNIX时间戳，单位毫秒。建议from的值相对于当前时间向前偏移至少1个周期。由于聚合运算的过程是将一个聚合周期范围内的数据点聚合到周期起始边界上，如果将from和to的范围设置在聚合周期内，会因为聚合未完成而造成查询数据为空，所以建议from参数相对于当前时间向前偏移至少1个周期。以5分钟聚合周期为例：假设当前时间点为10:35，10:30~10:35之间的原始数据会被聚合到10:30这个点上，所以查询5分钟数据点时from参数应为10:30或之前。 说明： 云监控会根据所选择的聚合粒度向前取整from参数；如：1607146998177
  --period
    required    string    body    指标监控数据的聚合粒度，取值范围：1，300，1200，3600，14400，86400；1为监控资源的实时数据；300为聚合5分钟粒度数据，表示5分钟一个数据点；1200为聚合20分钟粒度数据，表示20分钟一个数据点；3600为聚合1小时粒度数据，表示1小时一个数据点；14400为聚合4小时粒度数据，表示4小时一个数据点；86400为聚合1天粒度数据，表示1天一个数据点；聚合解释可查看：“[聚合含义](https://support.huaweicloud.com/ces_faq/ces_faq_0009.html)”。
  --to
    required    integer    body    查询数据截止时间UNIX时间戳，单位毫秒。from必须小于to；如：1607150598177。
  --metrics.[N].dimensions.[N].name
    optional    string    body    维度名称。
  --metrics.[N].dimensions.[N].value
    optional    string    body    维度值。
  --metrics.[N].metric_name
    optional    string    body    自定义指标名称
  --metrics.[N].namespace
    optional    string    body    自定义指标命名空间.格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_，service.item总长度最短为3，最大为32，service不能为“SYS”。namespace不能为AGT.ECS、SERVICE.BMS
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEC BatchListMetricData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC BatchListMetricData --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "filter": "string",
    "from": 0,
    "metrics": [
      {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "0f188262-c2a8-4eda-bc13-20f3a7969ebb"
          }
        ],
        "metric_name": "cpu_util",
        "namespace": "service.item"
      }
    ],
    "period": "string",
    "to": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC BatchListMetricData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].unit
    string    指标单位
  [N].datapoints.[N].max
    number    聚合周期内指标数据的最大值。
  [N].datapoints.[N].min
    number    聚合周期内指标数据的最小值。
  [N].datapoints.[N].average
    number    聚合周期内指标数据的平均值。
  [N].datapoints.[N].sum
    number    聚合周期内指标数据的求和值。
  [N].datapoints.[N].variance
    number    聚合周期内指标数据的方差。
  [N].datapoints.[N].timestamp
    integer    指标采集时间，UNIX时间戳，单位毫秒。
  [N].namespace
    string    指标命名空间，格式为service.item；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_，总长度最短为3，最大为32；各服务的命名空间可查看：“[服务命名空间](https://support.huaweicloud.com/usermanual-ces/zh-cn_topic_0202622212.html)”。
  [N].metric_name
    string    指标名称，例如弹性云服务器监控指标中的cpu_util；各服务的指标名称可查看：“[服务指标名称](https://support.huaweicloud.com/usermanual-ces/zh-cn_topic_0202622212.html)”。
  [N].dimensions.[N].name
    string    维度名称。
  [N].dimensions.[N].value
    string    维度值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "datapoints": [
        {
          "average": 0,
          "timestamp": 1484401920000
        },
        {
          "average": 1,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4050"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    },
    {
      "datapoints": [
        {
          "average": 2.3,
          "timestamp": 1484401920000
        },
        {
          "average": 1.2,
          "timestamp": 1484407920000
        }
      ],
      "dimensions": [
        {
          "name": "instance_id",
          "value": "33328f02-3814-422e-b688-bfdba93d4051"
        }
      ],
      "metric_name": "cpu_util",
      "namespace": "MINE.APP",
      "unit": "request/s"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IEC.000007",
  "error_msg": "The request body parameter is illegal: %s."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "IEC.000002",
  "error_msg": "X-Auth-Token not found in request head."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IEC.000005",
  "error_msg": "the current user have no access to service"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IEC.000022",
  "error_msg": "Resource not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IEC.000001",
  "error_msg": "Internal Server Error!"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
