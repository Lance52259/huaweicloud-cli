# ShowVDCMeterSummary

VDC管理员查询VDC资源计量（如果数据量超过100w，建议填写参数region_id）。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/vdcs/{{vdc_id}}/meters-summary`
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
  --start_time
    required    string    query    开始时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --time_zone
    required    string    query    时区信息。格式：Asia/Shanghai
  --az_id
    optional    string    query    可用分区ID。
  --limit
    optional    string    query    限制每页显示的条目数量，取值范围：1-100。
  --region_id
    optional    string    query    地域ID。
  --resource_type
    optional    string    query    资源类型。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段。
  --start
    optional    string    query    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowVDCMeterSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "az_id": "value",
    "end_time": "value",
    "limit": "value",
    "locale": "value",
    "region_id": "value",
    "resource_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummary --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "charge": null,
  "currency": null,
  "meter_summary": [
    {
      "az_id": null,
      "az_name": "all az",
      "charge": null,
      "end_time": null,
      "id": null,
      "region_id": null,
      "region_name": "All region",
      "resource_name": "ARS",
      "resource_num": "0",
      "resource_type": "hws.resource.type.ars",
      "start_time": null,
      "vdc_id": "5679ad18-6492-4663-a0ff-e3e2d3a41028"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
