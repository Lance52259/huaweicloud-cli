# ShowVDCMeterSummaryMeterKeyDetail

VDC管理员查询VDC该资源类型的计量指标详情（如果数据量超过100w，建议填写参数region_id）。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/vdcs/{{vdc_id}}/meters-summary/detail/meterkey`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --vdc_id
    required    string    path    VDC ID。
  --end_time
    required    string    query    结束时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --locale
    required    string    query    界面显示的语言类型。取值为：zh_CN（中文）或en_US（英文）。
  --meter_id
    required    string    query    计量指标ID。页面获取。
  --resource_id
    required    string    query    资源ID。唯一确定一条资源实例，格式：资源ID::资源名称。
  --start_time
    required    string    query    开始时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --time_zone
    required    string    query    时区信息。
  --limit
    optional    string    query    限制每页显示的条目数量，取值范围：1-100。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段。
  --start
    optional    string    query    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowVDCMeterSummaryMeterKeyDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummaryMeterKeyDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": "value",
    "locale": "value",
    "meter_id": "value",
    "resource_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummaryMeterKeyDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "meterDetails": [
    {
      "durTime": "310725",
      "endTime": "2018-01-07 18:00:00",
      "id": null,
      "meterUsage": "1",
      "meterValue": "86.31",
      "resourceId": "a33ffa33-60b7-494a-802c-285ee48009e7",
      "resourceName": "ljt_user",
      "startTime": "2018-01-04 03:41:15"
    }
  ],
  "meterName": "ECS-CPU",
  "meterUnit": "Number-Hour",
  "total": 21
}
```

## 常见错误码

该云服务暂无内置错误码数据。
