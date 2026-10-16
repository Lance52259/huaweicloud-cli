# ShowTopUrl

- 查询TOP100 URL明细。

- 支持查询90天内的数据。

- 查询跨度不能超过31天。

- 起始时间和结束时间，左闭右开，需要同时指定。如查询2021-10-24 00:00:00 到 2021-10-25 00:00:00
的数据，表示取 [2021-10-24 00:00:00, 2021-10-25 00:00:00)的统计数据。

- 开始时间、结束时间必须传毫秒级时间戳，且必须为凌晨0点整时刻点，如果传的不是凌晨0点整时刻点，返回数据可能与预期不一致。

- 流量类指标单位统一为Byte（字节）、请求数类指标单位统一为次数。用于查询指定域名、指定统计指标的明细数据。

- 单租户调用频率：5次/s。

- 云服务：CDN（CDN）
- 接口版本：v1
- 请求方式：`GET /v1.0/cdn/statistics/top-url`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_name
    required    string    query    域名列表，多个域名以逗号（半角）分隔，如：www.test1.com,www.test2.com，all表示查询名下全部域名。如果域名在查询时间段内无数据，结果将不返回该域名的信息。
  --end_time
    required    integer    query    查询结束时间戳（单位：毫秒）。该时间戳的取值在转化为日期格式后须满足以下格式：XXXX-XX-XX 00:00:00
  --start_time
    required    integer    query    查询起始时间戳（单位：毫秒）。该时间戳的取值在转化为日期格式后须满足以下格式：XXXX-XX-XX 00:00:00
  --stat_type
    required    string    query    参数类型支持：flux(流量),req_num(请求总数)。
  --enterprise_project_id
    optional    string    query    当用户开启企业项目功能时，该参数生效，表示查询资源所属项目，"all"表示所有项目。注意：当使用子帐号调用接口时，该参数必传。
    
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。
  --service_area
    optional    string    query    mainland_china(中国大陆)，outside_mainland_china(中国大陆境外)，默认为global(全球)。
```

## 请求示例

1. 执行 `hcloud CDN ShowTopUrl/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowTopUrl/v1 --skeleton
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
hcloud CDN ShowTopUrl/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_area
    string    服务区域。
  top_url_summary.[N].url
    string    URL名称。
  top_url_summary.[N].value
    integer    对应查询类型的值。（流量单位：Byte）
  top_url_summary.[N].start_time
    integer    查询起始时间戳。
  top_url_summary.[N].end_time
    integer    查询结束时间戳
  top_url_summary.[N].stat_type
    string    参数类型支持：flux(流量)，req_num(请求总数)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "service_area": "mainland",
  "top_url_summary": [
    {
      "end_time": 1511452799640,
      "start_time": 1511366400000,
      "stat_type": "req_num",
      "url": "www.test1.com",
      "value": 888
    },
    {
      "end_time": 1511452799640,
      "start_time": 1511366400000,
      "stat_type": "req_num",
      "url": "www.test2.com",
      "value": 666
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
