# ListSubscriptionProduct

查询当前站点SecMaster支持的商品清单

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/subscriptions/products`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    required    string    header    用户当前语言环境， zh-cn简体中文，en-us英文环境
```

## 请求示例

```bash
hcloud SecMaster ListSubscriptionProduct/v1 --cli-profile=profileName --project_id=value --X-Language=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  basic.cloud_service_type
    string    云服务产品的主服务类型，云脑默认为：xxx.service.type.sa
  basic.resource_type
    string    资源类型编码
  basic.resource_spec_code
    string    资源规格编码
  basic.resource_size_measure_id
    integer    资源容量度量标识
  basic.usage_factor
    string    使用量因子，按需计费必填，取值和话单中的使用量因子一致，云服务和使用量因子对应关系如下:
    云脑目前支持有：
    duration： 时间，主要针对主版本(basic、standard、professional)
    count：次数，主要针对安全编排
    flow：流量，主要针对日志分析和采集
    retention：保留，主要针对日志保留
  basic.usage_measure_id
    integer    使用量单位标识，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时，枚举值如下：
    4：小时
    10：GB（带宽按流量询价使用）
    11：MB（带宽按流量询价使用）
    13：Byte（带宽按流量询价使用）
  basic.region_id
    string    当前region编码，默认为null，即为当前region
  standard.cloud_service_type
    string    云服务产品的主服务类型，云脑默认为：xxx.service.type.sa
  standard.resource_type
    string    资源类型编码
  standard.resource_spec_code
    string    资源规格编码
  standard.resource_size_measure_id
    integer    资源容量度量标识
  standard.usage_factor
    string    使用量因子，按需计费必填，取值和话单中的使用量因子一致，云服务和使用量因子对应关系如下:
    云脑目前支持有：
    duration： 时间，主要针对主版本(basic、standard、professional)
    count：次数，主要针对安全编排
    flow：流量，主要针对日志分析和采集
    retention：保留，主要针对日志保留
  standard.usage_measure_id
    integer    使用量单位标识，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时，枚举值如下：
    4：小时
    10：GB（带宽按流量询价使用）
    11：MB（带宽按流量询价使用）
    13：Byte（带宽按流量询价使用）
  standard.region_id
    string    当前region编码，默认为null，即为当前region
  professional.cloud_service_type
    string    云服务产品的主服务类型，云脑默认为：xxx.service.type.sa
  professional.resource_type
    string    资源类型编码
  professional.resource_spec_code
    string    资源规格编码
  professional.resource_size_measure_id
    integer    资源容量度量标识
  professional.usage_factor
    string    使用量因子，按需计费必填，取值和话单中的使用量因子一致，云服务和使用量因子对应关系如下:
    云脑目前支持有：
    duration： 时间，主要针对主版本(basic、standard、professional)
    count：次数，主要针对安全编排
    flow：流量，主要针对日志分析和采集
    retention：保留，主要针对日志保留
  professional.usage_measure_id
    integer    使用量单位标识，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时，枚举值如下：
    4：小时
    10：GB（带宽按流量询价使用）
    11：MB（带宽按流量询价使用）
    13：Byte（带宽按流量询价使用）
  professional.region_id
    string    当前region编码，默认为null，即为当前region
  large_screen.cloud_service_type
    string    云服务产品的主服务类型，云脑默认为：xxx.service.type.sa
  large_screen.resource_type
    string    资源类型编码
  large_screen.resource_spec_code
    string    资源规格编码
  large_screen.resource_size_measure_id
    integer    资源容量度量标识
  large_screen.usage_factor
    string    使用量因子，按需计费必填，取值和话单中的使用量因子一致，云服务和使用量因子对应关系如下:
    云脑目前支持有：
    duration： 时间，主要针对主版本(basic、standard、professional)
    count：次数，主要针对安全编排
    flow：流量，主要针对日志分析和采集
    retention：保留，主要针对日志保留
  large_screen.usage_measure_id
    integer    使用量单位标识，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时，枚举值如下：
    4：小时
    10：GB（带宽按流量询价使用）
    11：MB（带宽按流量询价使用）
    13：Byte（带宽按流量询价使用）
  large_screen.region_id
    string    当前region编码，默认为null，即为当前region
  log_collection.cloud_service_type
    string    云服务产品的主服务类型，云脑默认为：xxx.service.type.sa
  log_collection.resource_type
    string    资源类型编码
  log_collection.resource_spec_code
    string    资源规格编码
  log_collection.resource_size_measure_id
    integer    资源容量度量标识
  log_collection.usage_factor
    string    使用量因子，按需计费必填，取值和话单中的使用量因子一致，云服务和使用量因子对应关系如下:
    云脑目前支持有：
    duration： 时间，主要针对主版本(basic、standard、professional)
    count：次数，主要针对安全编排
    flow：流量，主要针对日志分析和采集
    retention：保留，主要针对日志保留
  log_collection.usage_measure_id
    integer    使用量单位标识，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时，枚举值如下：
    4：小时
    10：GB（带宽按流量询价使用）
    11：MB（带宽按流量询价使用）
    13：Byte（带宽按流量询价使用）
  log_collection.region_id
    string    当前region编码，默认为null，即为当前region
  log_retention.cloud_service_type
    string    云服务产品的主服务类型，云脑默认为：xxx.service.type.sa
  log_retention.resource_type
    string    资源类型编码
  log_retention.resource_spec_code
    string    资源规格编码
  log_retention.resource_size_measure_id
    integer    资源容量度量标识
  log_retention.usage_factor
    string    使用量因子，按需计费必填，取值和话单中的使用量因子一致，云服务和使用量因子对应关系如下:
    云脑目前支持有：
    duration： 时间，主要针对主版本(basic、standard、professional)
    count：次数，主要针对安全编排
    flow：流量，主要针对日志分析和采集
    retention：保留，主要针对日志保留
  log_retention.usage_measure_id
    integer    使用量单位标识，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时，枚举值如下：
    4：小时
    10：GB（带宽按流量询价使用）
    11：MB（带宽按流量询价使用）
    13：Byte（带宽按流量询价使用）
  log_retention.region_id
    string    当前region编码，默认为null，即为当前region
  log_analysis.cloud_service_type
    string    云服务产品的主服务类型，云脑默认为：xxx.service.type.sa
  log_analysis.resource_type
    string    资源类型编码
  log_analysis.resource_spec_code
    string    资源规格编码
  log_analysis.resource_size_measure_id
    integer    资源容量度量标识
  log_analysis.usage_factor
    string    使用量因子，按需计费必填，取值和话单中的使用量因子一致，云服务和使用量因子对应关系如下:
    云脑目前支持有：
    duration： 时间，主要针对主版本(basic、standard、professional)
    count：次数，主要针对安全编排
    flow：流量，主要针对日志分析和采集
    retention：保留，主要针对日志保留
  log_analysis.usage_measure_id
    integer    使用量单位标识，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时，枚举值如下：
    4：小时
    10：GB（带宽按流量询价使用）
    11：MB（带宽按流量询价使用）
    13：Byte（带宽按流量询价使用）
  log_analysis.region_id
    string    当前region编码，默认为null，即为当前region
  soar.cloud_service_type
    string    云服务产品的主服务类型，云脑默认为：xxx.service.type.sa
  soar.resource_type
    string    资源类型编码
  soar.resource_spec_code
    string    资源规格编码
  soar.resource_size_measure_id
    integer    资源容量度量标识
  soar.usage_factor
    string    使用量因子，按需计费必填，取值和话单中的使用量因子一致，云服务和使用量因子对应关系如下:
    云脑目前支持有：
    duration： 时间，主要针对主版本(basic、standard、professional)
    count：次数，主要针对安全编排
    flow：流量，主要针对日志分析和采集
    retention：保留，主要针对日志保留
  soar.usage_measure_id
    integer    使用量单位标识，按需询价必填，例如按小时询价，使用量值为1，使用量单位为小时，枚举值如下：
    4：小时
    10：GB（带宽按流量询价使用）
    11：MB（带宽按流量询价使用）
    13：Byte（带宽按流量询价使用）
  soar.region_id
    string    当前region编码，默认为null，即为当前region
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "basic": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "secmaster.basic",
    "resource_type": "xxx.resource.type.secmaster.typical",
    "usage_factor": "duration",
    "usage_measure_id": 4
  },
  "large_screen": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "cspm.largescreen",
    "resource_type": "xxx.resource.type.secmaster.cspm",
    "usage_factor": "duration",
    "usage_measure_id": 4
  },
  "log_analysis": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 10,
    "resource_spec_code": "secmaster.basic",
    "resource_type": "xxx.resource.type.secmaster.siem",
    "usage_factor": "flow",
    "usage_measure_id": 10
  },
  "log_collection": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 10,
    "resource_spec_code": "secmaster.basic",
    "resource_type": "xxx.resource.type.secmaster.siem",
    "usage_factor": "flow",
    "usage_measure_id": 10
  },
  "log_retention": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 17,
    "resource_spec_code": "secmaster.basic",
    "resource_type": "xxx.resource.type.secmaster.siem",
    "usage_factor": "retention",
    "usage_measure_id": 17
  },
  "professional": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "secmaster.professional",
    "resource_type": "xxx.resource.type.secmaster.typical",
    "usage_factor": "duration",
    "usage_measure_id": 4
  },
  "soar": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "soar.action",
    "resource_type": "xxx.resource.type.secmaster.soar",
    "usage_factor": "count",
    "usage_measure_id": 14
  },
  "standard": {
    "cloud_service_type": "xxx.service.type.sa",
    "region_id": "demo-region",
    "resource_size_measure_id": 14,
    "resource_spec_code": "secmaster.standard",
    "resource_type": "xxx.resource.type.secmaster.typical",
    "usage_factor": "duration",
    "usage_measure_id": 4
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
