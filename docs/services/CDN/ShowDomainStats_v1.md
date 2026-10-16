# ShowDomainStats

- 支持查询90天内的数据。

- 支持多指标同时查询，不超过5个。

- 最多同时指定20个域名。

- 起始时间和结束时间需要同时指定，左闭右开，毫秒级时间戳，且时间点必须为与查询时间间隔参数匹配的整时刻点。比如查询时间间隔为5分钟时，起始时间和结束时间必须为5分钟整时刻点，如：0分、5分、10分、15分等，如果时间点与时间间隔不匹配，返回数据可能与预期不一致。统一用开始时间表示一个时间段，如：2019-01-24 20:15:00 表示取 [20:15:00, 20:20:00)的统计数据，且左闭右开。

- action取值：detail,summary

- 流量类指标单位统一为Byte（字节）、带宽类指标单位统一为bit/s（比特/秒）、请求数类和状态码类指标单位统一为次数。用于查询指定域名、指定统计指标的明细数据。

- 单租户调用频率：15次/s。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/statistics/domain-stats`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --action
    required    string    query    - 动作名称，可选summary、detail。
    - summary：查询汇总数据
    - detail：查询数据详情。
  --domain_name
    required    string    query    域名列表，多个域名以逗号（半角）分隔，如：www.test1.com,www.test2.com，all表示查询名下全部域名。如果域名在查询时间段内无数据，结果将不返回该域名的信息。
  --end_time
    required    integer    query    - 查询结束时间戳，需与开始时间戳同时指定，左闭右开，设置方式如下：
    
    - interval为300时，end_time设置为整5分钟时刻点，如：1631243700000(对应2021-09-10
    11:15:00)
    
    - interval为3600时，end_time设置为整小时时刻点，如：1631325600000(对应2021-09-11
    10:00:00)
    
    - interval为86400时，end_time设置为东8区零点时刻点，如：1631376000000(对应2021-09-12
    00:00:00)
  --start_time
    required    integer    query    - 查询起始时间戳，需与结束时间戳同时指定，左闭右开，设置方式如下：
    
    - interval为300时，start_time设置为整5分钟时刻点，如：1631240100000(对应2021-09-10
    10:15:00)
    
    - interval为3600时，start_time设置为整小时时刻点，如：1631239200000(对应2021-09-10
    10:00:00)
    
    - interval为86400时，start_time设置为东8区零点时刻点，如：1631203200000(对应2021-09-10
    00:00:00)
  --stat_type
    required    string    query    - 网络资源消耗：
      - bw（带宽）
      - flux（流量）
      - bs_bw（回源带宽）
      - bs_flux（回源流量）
    - 访问情况：
      - req_num（请求总数）
      - hit_num（请求命中次数）
      - bs_num（回源总数）
      - bs_fail_num（回源失败数）
      - hit_flux（命中流量）
    - HTTP状态码（组合指标）：
      - http_code_2xx（状态码汇总2xx）
      - http_code_3xx（状态码汇总3xx）
      - http_code_4xx（状态码汇总4xx）
      - http_code_5xx（状态码汇总5xx）
      - bs_http_code_2xx（回源状态码汇总2xx）
      - bs_http_code_3xx（回源状态码汇总3xx）
      - bs_http_code_4xx（回源状态码汇总4xx）
      - bs_http_code_5xx（回源状态码汇总5xx）
      - status_code_2xx（状态码详情2xx）
      - status_code_3xx（状态码详情3xx）
      - status_code_4xx（状态码详情4xx）
      - status_code_5xx（状态码详情5xx）
      - bs_status_code_2xx（回源状态码详情2xx）
      - bs_status_code_3xx（回源状态码详情3xx）
      - bs_status_code_4xx（回源状态码详情4xx）
      - bs_status_code_5xx（回源状态码详情5xx）
      - status_code和bs_status_code不能一起查询
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --group_by
    optional    string    query    数据分组方式，可选domain，默认不分组。
  --interval
    optional    integer    query    - 查询时间间隔，单位：秒，取值说明：
    - 300(5分钟)：最大查询跨度2天
    - 3600(1小时)：最大查询跨度7天
    - 86400(1天)：最大查询跨度31天
    - 如果不传，默认取对应时间跨度的最小间隔。
  --service_area
    optional    string    query    服务区域：mainland_china（默认）、outside_mainland_china，当查询回源类指标时该参数无效。
```

## 请求示例

1. 执行 `hcloud CDN ShowDomainStats/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowDomainStats/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "action": "value",
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "group_by": "value",
    "interval": 1,
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

```bash
hcloud CDN ShowDomainStats/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.{*}
    object    按指定的分组方式组织的数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "503": [
      1000,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0
    ],
    "504": [
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      0,
      1000
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
