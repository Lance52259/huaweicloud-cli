# ShowTopDomainNames

- 查询TOP域名。

- 支持查询90天内的数据。

- 查询时间跨度不能超过1天。

- 起始时间和结束时间，左闭右开，必须同时指定。如查询2022-10-24 00:00:00 到 2022-10-25 00:00:00 的数据，表示取 [2022-10-24 00:00:00, 2022-10-25 00:00:00)的统计数据。

- 起始时间、结束时间必须传整点毫秒级时间戳。

- 流量类指标单位统一为Byte（字节）、带宽类指标单位统一为bit/s（比特/秒）、请求数类和状态码类指标单位统一为次数。用于查询指定域名、指定统计指标的明细数据。

- 单租户调用频率：5次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1/cdn/statistics/top-domain-names`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    required    integer    query    - 查询结束时间戳，时间戳应设置需为整点时间戳，设置方式如下：
    - interval为3600时，end_time设置为整小时时刻点，如：1631325600000(对应2021-09-11 10:00:00)
    - interval为86400时，end_time设置为东8区零点时刻点，如：1631376000000(对应2021-09-12 00:00:00)
  --start_time
    required    integer    query    - 查询起始时间戳，时间戳应设置需为整点时间戳，设置方式如下：
    - interval为3600时，start_time设置为整小时时刻点，如：1631239200000(对应2021-09-10 10:00:00)
    - interval为86400时，start_time设置为东8区零点时刻点，如：1631203200000(对应2021-09-10 00:00:00)
  --stat_type
    required    string    query    - 统计类型
    - 目前只支持bw（带宽），flux（流量），req_num（请求总数）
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
  --limit
    optional    integer    query    **参数解释：**
    top域名查询数量
    **约束限制：**
    不涉及
    **取值范围：**
    0-500
    **默认取值：**
    20
  --service_area
    optional    string    query    **参数解释：**
    服务范围
    **约束限制：**
    当查询回源类指标时，该参数无效
    **取值范围：**
    - mainland_china：中国大陆
    - outside_mainland_china：中国大陆境外
    **默认取值：**
    - mainland_china：中国大陆
```

## 请求示例

1. 执行 `hcloud CDN ShowTopDomainNames/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowTopDomainNames/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "end_time": 1,
    "enterprise_project_id": "value",
    "limit": 1,
    "service_area": "value",
    "start_time": 1,
    "stat_type": "value"
  }
}
```

```bash
hcloud CDN ShowTopDomainNames/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  top_domain_names
    array    top域名信息
  top_domain_names.{*}
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "top_domain_names": [
    {
      "{*}": {}
    }
  ]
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
