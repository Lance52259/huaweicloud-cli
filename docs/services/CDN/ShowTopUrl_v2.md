# ShowTopUrl

查询TOP100 URL明细数据，支持查询流量、请求数指标的明细数据。
- 支持查询90天内的数据。
- 查询跨度不能超过31天。
- 起始时间和结束时间，左闭右开，需要同时指定。如查询2021-10-24 00:00:00 到 2021-10-25 00:00:00 的数据，表示取 [2021-10-24 00:00:00, 2021-10-25 00:00:00)的统计数据。
- 开始时间、结束时间必须传毫秒级时间戳，且必须为凌晨0点整时刻点，如果传的不是凌晨0点整时刻点，返回数据可能与预期不一致。
- 流量类指标单位统一为Byte（字节）、请求数类指标单位统一为次数。用于查询指定域名、指定统计指标的明细数据。
- 单租户调用频率：5次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/statistics/top-url`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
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
    该参数只能传0点毫秒时间戳
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --start_time
    required    integer    query    **参数解释：**
    查询起始时间戳
    **约束限制：**
    该参数只能传0点毫秒时间戳
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --stat_type
    required    string    query    **参数解释：**
    统计指标类型
    **约束限制：**
    不涉及
    **取值范围：**
    - flux：流量
    - req_num：请求数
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
    不涉及
    **取值范围：**
    - mainland_china：中国大陆
    - outside_mainland_china：中国大陆境外
    - global：全球
    **默认取值：**
    global：全球
```

## 请求示例

1. 执行 `hcloud CDN ShowTopUrl/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowTopUrl/v2 --skeleton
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
hcloud CDN ShowTopUrl/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_area
    string    **参数解释：**
    服务范围
    **取值范围：**
    - mainland_china：中国大陆
    - outside_mainland_china：中国大陆境外
    - global：全球
  top_url_summary
    array    **参数解释：**
    数据详情
    **取值范围：**
    不涉及
  top_url_summary.end_time
    integer    **参数解释：**
    查询结束时间戳
    **取值范围：**
    不涉及
  top_url_summary.start_time
    integer    **参数解释：**
    查询起始时间戳
    **取值范围：**
    不涉及
  top_url_summary.stat_type
    string    **参数解释：**
    统计指标类型
    **取值范围：**
    - flux：流量
    - req_num：请求总数
  top_url_summary.url
    string    **参数解释：**
    URL名称
    **取值范围：**
    不涉及
  top_url_summary.value
    integer    **参数解释：**
    对应查询类型的值
    **取值范围：**
    若值为流量，流量单位：Byte
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "service_area": "string",
  "top_url_summary": [
    {
      "end_time": 0,
      "start_time": 0,
      "stat_type": "string",
      "url": "string",
      "value": 0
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
