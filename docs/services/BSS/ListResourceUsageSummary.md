# ListResourceUsageSummary

客户在自建平台查询自己的资源使用量汇总。

>![](public_sys-resources/icon-note.gif) **说明：** 
>-   当前仅支持查询CDN、OBS、IEC和VPC四种云服务类型的资源用量汇总，仅针对95计费场景。
>-   使用量汇总列表只包含月汇总金额和资源ID，若要查询具体某个资源的用量明细，请调用[查询资源用量明细](https://support.huaweicloud.com/api-oce/zh-cn_topic_0000001190606757.html)接口获取。

- 云服务：BSS（BSS）
- 接口版本：v2
- 请求方式：`GET /v2/bills/customer-bills/resources/usage/summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，字段预留。默认zh_CN，枚举：zh_CN：中文 en_US：英文
  --bill_cycle
    required    string    query    账期，东八区时间，格式为yyyy-MM。
  --resource_type_code
    required    string    query    资源类型编码，当前仅支持：hws.resource.type.cdn：CDN,hws.resource.type.obs：云存储,hws.resource.type.bandwidth：固定带宽,hws.resource.type.edgebandwidth：边缘固定带宽.资源类型和云服务类型的对应关系可调用[根据云服务类型查询资源列表](https://support.huaweicloud.com/api-oce/qct_00003.html)接口获取。
  --service_type_code
    required    string    query    云服务类型，当前仅支持：hws.service.type.cdn：内容分发网络,hws.service.type.obs：对象存储服务,hws.service.type.vpc：虚拟私有云,hws.service.type.iec：智能边缘云
  --usage_type
    required    string    query    使用量类型编码，目前仅支持：95Peak：中国大陆月95峰值带宽_1024进制,95peak_1000：中国大陆月95峰值带宽_1000进制,bandwidth95peak：95峰值带宽,95peak_plus：增强型95峰值.资源类型和使用量类型的对应关系可调用[查询使用量类型列表接](https://support.huaweicloud.com/api-oce/qct_00004.html)口获取。
  --limit
    optional    integer    query    每次查询的数量限制。默认值为10。
  --offset
    optional    integer    query    偏移量，从0开始。默认值为0。 说明： offset用于分页处理，如不涉及分页，请使用默认值0。offset表示相对于满足条件的第一个数据的偏移量。如offset = 1，则返回满足条件的第二个数据至最后一个数据。例如，满足查询条件的结果共10条数据，limit取值为10，offset取值为1，则返回的数据为2~10，第一条数据不返回。
```

## 请求示例

1. 执行 `hcloud BSS ListResourceUsageSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BSS ListResourceUsageSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "bill_cycle": "value",
    "limit": 1,
    "offset": 1,
    "resource_type_code": "value",
    "service_type_code": "value",
    "usage_type": "value"
  }
}
```

```bash
hcloud BSS ListResourceUsageSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总条数。
  summary_usage_info_list.[N].resource_id
    string    资源ID。
  summary_usage_info_list.[N].actual_days
    string    有效天数，精度最高返回小数点后20位。  说明： 计算方式为上报的点数/288所得出的值。其中288为一天的点数，5分钟为一个点数单位。计算95费用时，因95费用是按月定价，若实际不足月，则是使用官网价*折扣*actual_days/当月天数，来计算费用明细。
  summary_usage_info_list.[N].band_width
    string    计费带宽的按月汇总。  说明： 每月2日20点后可查询上月数据；若查询当月数据，则为空。
  summary_usage_info_list.[N].monthly_guaranteed_band_width
    string    月保底带宽的按月汇总。  说明： 每月2日20点后可查询上月数据；若查询当月数据，则为空。该字段为预留值，当前始终为空；当场景为95增强时才返回数值。
  summary_usage_info_list.[N].monthly_peak_band_width
    string    月峰值带宽。  说明： 每月2日20点后可查询上月数据；若查询当月数据，则为空。该字段为预留值，当前始终为空；当场景为95增强时才返回数值。
  summary_usage_info_list.[N].band_width_measure_id
    integer    带宽单位，您可以调用查询度量单位列表接口获取。若所有带宽为空，则该字段为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "summary_usage_info_list": [
    {
      "actual_days": "0.1",
      "band_width": "66.56",
      "band_width_measure_id": 51,
      "monthly_guaranteed_band_width": null,
      "monthly_peak_band_width": null,
      "resource_id": "resourceinstanceid-00-000-0001"
    },
    {
      "actual_days": "0.1",
      "band_width": "66.56",
      "band_width_measure_id": 51,
      "monthly_guaranteed_band_width": null,
      "monthly_peak_band_width": null,
      "resource_id": "resourceinstanceid-00-000-0002"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
