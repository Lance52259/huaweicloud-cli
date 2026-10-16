# ListMetricsData

查询云服务话单记录，用于将将计量数据同步到外部系统中，请勿并发调用该接口。
按照云服务累计模式计费价格：
1. DURATION：累计使用时长，费用 = 使用时长 * 使用量 * 单价
2. USAGE：累计使用量，费用 = 使用量 * 单价

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/metering/v3.0/query-metrics-data`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    body    租户ID，一级VDC用户可指定，查询该租户内计量数据
  --end_time
    required    string    body    结束时间，格式：yyyy-MM-dd HH:mm:ss，结束时间大于开始时间且满足查询周期时间间隔，举例说明：2023-01-17 10:00:00
  --period
    required    string    body    查询周期
    1. hourly：查询开始时间和结束时间的间隔不能超过一周，且时间截取到小时。举例说明：2023-01-10 10:00:00
    2. daily：查询开始时间和结束时间的间隔不能超过一月，且时间截取到自然天。举例说明：2023-01-10 00:00:00
    3. monthly：查询开始时间和结束时间的间隔不能超过一年，且时间截取到自然月。举例说明：2023-01-01 00:00:00
  --region_code
    required    string    body    区域
  --start_time
    required    string    body    开始时间，格式：yyyy-MM-dd HH:mm:ss，举例说明：2023-01-10 10:00:00
  --time_zone
    required    string    body    查询时区，服务端不支持指定时区，默认返回服务端时区
  --cloud_service_type_code
    optional    string    body    云服务类型编码
  --limit
    optional    integer    body    每页显示的条目数量，取值范围：0-1000
  --locale
    optional    string    body    查询语言，默认为en_US
  --marker
    optional    string    body    分页查询的起始位置，空：表示从首页开始查询，连续翻页查询时提供前次响应中的marker
  --resource_id.[N]
    optional    array<string>    body    RESOURCE ID，资源ID
  --resource_type_code
    optional    string    body    云资源类型编码
  --upper_vdc_id
    optional    string    body    一级VDC ID
  --vdc_id
    optional    string    body    VDC ID，查询指定VDC计量数据，vdc_id和upper_vdc_id二选一
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListMetricsData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListMetricsData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_service_type_code": "value",
    "domain_id": "value",
    "end_time": "value",
    "limit": 1,
    "locale": "value",
    "marker": "value",
    "period": "value",
    "region_code": "value",
    "resource_id": [
      {}
    ],
    "resource_type_code": "value",
    "start_time": "value",
    "time_zone": "value",
    "upper_vdc_id": "value",
    "vdc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListMetricsData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": "2023-08-08 00:00:00",
  "marker": "",
  "metrics": [
    {
      "accumulate_mode": "DURATION",
      "az_code": "fsp137.type1",
      "bss_params": "::volume-adb6",
      "cloud_infra_id": "",
      "cloud_service_type_code": "hws.service.type.evs",
      "end_time": "2023-08-07 20:00:00",
      "enterprise_project_id": "",
      "extend_params": "",
      "id": "3777baf4-77be-44cc-b13a-a0c22bf087ce",
      "meter_unit_id": "-1",
      "meter_unit_name": "",
      "price": "100",
      "price_unit": "GB",
      "record_type": "20",
      "region_code": "cn-global-1",
      "resource_display_name": "volume-adb6",
      "resource_id": "c2df0ff4-6a64-4a4d-8d1e-36bea6a54728",
      "resource_spec_code": "IPSAN",
      "resource_type_code": "hws.resource.type.volume",
      "spec_define_id": "52c29f30-3531-4b44-afc4-fb5eba696815",
      "spec_define_name": "IPSAN(IPSAN_SATA)",
      "start_time": "2023-08-07 19:34:50",
      "tag": "",
      "upper_vdc_id": "66e351a6-e196-499c-8fd4-497be8046a0b",
      "usage_duration": "1510",
      "usage_value": "10",
      "user_id": "8ae439ae90df4042944592840e1f005b",
      "vdc_id": "f3a44f11-b069-4385-8a27-022d6d48f93f"
    }
  ],
  "start_time": "2023-08-07 00:00:00",
  "time_zone": "Asia/Shanghai",
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
