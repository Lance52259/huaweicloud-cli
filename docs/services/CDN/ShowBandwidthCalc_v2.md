# ShowBandwidthCalc

- 查询域名带宽峰值类数据。

- 支持查询90天内的数据。

- 查询时间跨度不能超过31天。

- 起始时间和结束时间，左闭右开。如查询2022-10-24 00:00:00 到 2022-10-25 00:00:00 的数据，表示取 [2022-10-24 00:00:00, 2022-10-25 00:00:00)的统计数据。

- 起始时间、结束时间必须传毫秒级时间戳，起始时间和结束时间必须同时指定。

- 流量类指标单位统一为Byte（字节）、带宽类指标单位统一为bit/s（比特/秒）、峰值类指标单位统一为bps（比特率），请求数类和状态码类指标单位统一为次数。用于查询指定域名、指定统计指标的明细数据。

- 单租户调用频率：2次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/statistics/bandwidth-calc`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --calc_type
    required    string    query    查询类别，目前支持bw_95（95峰值带宽），bw_peak（日峰值月平均带宽），bw_95_average(95月平均带宽)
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

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ShowBandwidthCalc/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowBandwidthCalc/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "calc_type": "value",
    "domain_name": "value",
    "end_time": 1,
    "enterprise_project_id": "value",
    "service_area": "value",
    "start_time": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ShowBandwidthCalc/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidth_calc
    object    95峰值，日峰值月平均线信息
  bandwidth_calc.{*}
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_calc": {
    "{*}": {}
  }
}
```
### 错误响应示例（HTTP 400）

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
