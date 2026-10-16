# ShowDomainItemDetails

- 支持查询90天内的数据。
- 查询跨度不能超过7天。
- 最多同时指定100个域名。
- 起始时间和结束时间，左闭右开，需要同时指定。
- 开始时间、结束时间必须传毫秒级时间戳，且必须为5分钟整时刻点，如：0分、5分、10分、15分等，如果传的不是5分钟时刻点，返回数据可能与预期不一致。
- 统一用开始时间表示一个时间段，如：2019-01-24 20:15:00 表示取 [20:15:00, 20:20:00)的统计数据，且左闭右开。
- 流量类指标单位统一为Byte（字节）、带宽类指标单位统一为bit/s（比特/秒）、请求数类指标单位统一为次数。用于查询指定域名、指定统计指标的明细数据。
- 如果传的是多个域名，则每个域名的数据分开返回。
- 支持同时查询多个指标，不超过10个。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/statistics/domain-item-details`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    query    域名列表，多个域名以逗号（半角）分隔，如：www.test1.com,www.test2.com，all表示查询名下全部域名。如果域名在查询时间段内无数据，结果将不返回该域名的信息。
  --end_time
    required    integer    query    查询结束时间戳，必须设为5分钟整时刻点
  --start_time
    required    integer    query    查询起始时间戳，必须设为5分钟整时刻点
  --stat_type
    required    string    query    网络资源消耗：
    - bw（带宽）
    - flux（流量）
    - bs_bw(回源带宽)
    - bs_flux（回源流量）
    
    访问情况：
    - req_num（请求总数）
    - hit_num（请求命中次数）
    - bs_num(回源总数)
    - bs_fail_num(回源失败数)
    - hit_flux（命中流量）
    
    HTTP状态码（组合指标）：
    - http_code_2xx(状态码汇总2xx)
    - http_code_3xx(状态码汇总3xx)
    - http_code_4xx(状态码汇总4xx)
    - http_code_5xx(状态码汇总5xx)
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
    - status_code和bs_status_code不能一起查询，否则数据会不准确，status_code不支持指定服务区域
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，不传表示查询默认项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --service_area
    optional    string    query    mainland_china(中国大陆)，outside_mainland_china(中国大陆境外)，默认为mainland_china。
```

## 请求示例

1. 执行 `hcloud CDN ShowDomainItemDetails/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowDomainItemDetails/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

```bash
hcloud CDN ShowDomainItemDetails/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_item_details.start_time
    integer    数据起始时间戳，可能与请求时间不一致
  domain_item_details.end_time
    integer    数据结束时间戳，可能与请求时间不一致
  domain_item_details.stat_type
    string    指标类型
  domain_item_details.domains.[N].{*}
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_item_details": {
    "domains": [
      {
        "domain_name": "www.test1.com",
        "flux": [
          1,
          2,
          3,
          4,
          5,
          6,
          7,
          8,
          9,
          10,
          11,
          12
        ]
      },
      {
        "domain_name": "www.test2.com",
        "flux": [
          1,
          2,
          3,
          4,
          5,
          6,
          7,
          8,
          9,
          10,
          11,
          12
        ]
      }
    ],
    "end_time": 1515999600000,
    "start_time": 1515996000000,
    "stat_type": "flux"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
