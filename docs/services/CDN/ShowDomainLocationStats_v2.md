# ShowDomainLocationStats

查询域名的汇总统计数据或明细数据。支持域名、国家及地区、省份、运营商分组查询，支持查询域名的带宽、流量、请求数、HTTP状态码等指标。
- 支持查询90天内的数据。
- 支持多指标同时查询，不超过5个。
- 最多同时指定20个域名。
- 起始时间和结束时间需要同时指定，左闭右开，毫秒级时间戳，且时间点必须为与查询时间间隔参数匹配的整时刻点。比如查询时间间隔为5分钟时，起始时间和结束时间必须为5分钟整时刻点，如：0分、5分、10分、15分等，如果时间点与时间间隔不匹配，返回数据可能与预期不一致。统一用开始时间表示一个时间段，如：2019-01-24 20:15:00 表示取 [20:15:00, 20:20:00)的统计数据，且左闭右开。
- 流量类指标单位统一为Byte（字节）、带宽类指标单位统一为bit/s（比特/秒）、请求数类和状态码类指标单位统一为次数。用于查询指定域名、指定统计指标的区域运营商明细数据。
- 单租户调用频率：15次/s。
- QPS(每秒请求数)：当action传location_detail、stat_type传req_num时，可自行根据接口返回值计算QPS(每秒请求数)，计算方法：单个查询粒度内的请求数/查询时间粒度(interval)。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/statistics/domain-location-stats`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --action
    required    string    query    **参数解释：**
    查询数据类型
    **约束限制：**
    不涉及
    **取值范围：**
    - location_summary：查询汇总数据
    - location_detail：查询明细数据
    **默认取值：**
    不涉及
  --domain_name
    required    string    query    **参数解释：**
    域名列表
    > 如果域名在查询时间段内无数据，结果将不返回该域名的信息
    
    **约束限制：**
    仅支持查询已经在CDN创建成功的域名
    **取值范围：**
    - all表示查询名下全部域名
    - 多个域名以逗号（半角）分隔，如：www.test1.com,www.test2.com
    **默认取值：**
    不涉及
  --end_time
    required    integer    query    **参数解释：**
    查询结束时间戳
    **约束限制：**
    需与起始时间戳同时指定，左闭右开
    **取值范围：**
    - 若查询5分钟时间粒度（即interval为300）数据，end_time设置为整5分钟时刻点，如：1631240100000）对应2021-09-10 10:15:00）
    - 若查询1小时时间粒度（即interval为3600）数据，end_time设置为整小时时刻点，如：1631239200000（对应2021-09-10 10:00:00）
    - 若查询1天时间粒度（即interval为86400）数据，end_time设置为东8区零点时刻点，如：1631203200000（对应2021-09-10 00:00:00）
    **默认取值：**
    不涉及
  --start_time
    required    integer    query    **参数解释：**
    查询起始时间戳
    **约束限制：**
    需与结束时间戳同时指定，左闭右开
    **取值范围：**
    - 若查询5分钟时间粒度（即interval为300）数据，start_time设置为整5分钟时刻点，如：1631240100000(对应2021-09-10 10:15:00)
    - 若查询1小时时间粒度（即interval为3600）数据，start_time设置为整小时时刻点，如：1631239200000(对应2021-09-10 10:00:00)
    - 若查询1天时间粒度（即interval为86400）数据，start_time设置为东8区零点时刻点，如：1631203200000(对应2021-09-10 00:00:00)
    **默认取值：**
    不涉及
  --stat_type
    required    string    query    **参数解释：**
    统计指标类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 网络资源消耗
      - bw：带宽
      - flux：流量
    - 访问情况
      - req_num：请求总数
    - HTTP状态码（组合指标）
      - http_code_2xx：状态码汇总2xx
      - http_code_3xx：状态码汇总3xx
      - http_code_4xx：状态码汇总4xx
      - http_code_5xx：状态码汇总5xx
      - status_code_2xx：状态码详情2xx
      - status_code_3xx：状态码详情3xx
      - status_code_4xx：状态码详情4xx
      - status_code_5xx：状态码详情5xx
    **默认取值：**
    不涉及
  --country
    optional    string    query    **参数解释：**
    国家&地区编码
    **约束限制：**
    - 查询运营商统计数据时，不传该参数
    - 查询top_url数据时，不传该参数
    - 查询区域情况数据时，该参数只能传cn(中国)
    
    **取值范围：**
    - 多个以英文逗号分隔
    - all表示全部，取值见附录
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释：**
    企业项目id
    > 您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id
    
    **约束限制：**
    - 当用户开启企业项目功能时，该参数生效，表示查询资源所属项目
    - 当使用子账号调用接口时，该参数必传
    **取值范围：**
    all表示所有项目
    **默认取值：**
    不涉及
  --group_by
    optional    string    query    **参数解释：**
    数据分组方式
    **约束限制：**
    不涉及
    **取值范围：**
    - 多个以英文逗号分隔
    - domain：按域名分组
    - country：按国际&地区分组
    - province：按省份分组
    - isp：按运营商分组
    **默认取值：**
    默认不分组
  --interval
    optional    integer    query    **参数解释：**
    查询时间粒度
    **约束限制：**
    - 查询跨度不超过1天时，支持5分钟粒度、1小时粒度
    - 查询跨度不超过7天时，支持5分钟、1小时粒度、1天粒度
    - 查询跨度不超过31天时，支持1小时粒度、1天粒度
    
    **取值范围：**
    - 300：采样时间间隔为5分钟，单位：秒
    - 3600：采样时间间隔为1小时，单位：秒
    - 86400：采样时间间隔为1天，单位：秒
    **默认取值：**
    默认取对应查询时间跨度的最小时间间隔
    > 时间跨度小于等于7天，最小时间间隔为300；时间跨度大于7天，最小时间间隔为3600
  --ip_version
    optional    string    query    **参数解释：**
    客户端传输协议
    **约束限制：**
    仅支持选择单一协议，不可同时配置IPv4、IPv6
    **取值范围：**
    - IPv4
    - IPv6
    - 如果不传，默认查询全部
    **默认取值：**
    不涉及
  --isp
    optional    string    query    **参数解释：**
    运营商编码
    **约束限制：**
    不涉及
    **取值范围：**
    - 多个以英文逗号分隔
    - all表示全部，取值见附录
    **默认取值：**
    不涉及
  --province
    optional    string    query    **参数解释：**
    省份编码
    **约束限制：**
    当country为cn（中国）时，该参数生效
    **取值范围：**
    - 多个以英文逗号分隔
    - all表示全部，取值见附录
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud CDN ShowDomainLocationStats/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowDomainLocationStats/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "action": "value",
    "country": "value",
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "group_by": "value",
    "interval": 1,
    "ip_version": "value",
    "isp": "value",
    "province": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

```bash
hcloud CDN ShowDomainLocationStats/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_by
    string    **参数解释：**
    数据分组方式
    **取值范围：**
    - domain：按域名分组
    - country：按国际&地区分组
    - province：按省份分组
    - isp：按运营商分组
  result
    object    **参数解释：**
    按指定的分组方式组织的数据
    **取值范围：**
    不涉及
  result.{*}
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_by": "string",
  "result": {
    "{*}": {}
  }
}
```
### 错误响应示例（HTTP default）

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
