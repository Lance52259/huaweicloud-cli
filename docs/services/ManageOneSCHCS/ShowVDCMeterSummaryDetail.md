# ShowVDCMeterSummaryDetail

VDC管理员查询VDC资源计量详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/vdcs/{{vdc_id}}/meters-summary/detail`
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
  --resource_type
    required    string    query    资源类型。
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
  --resource_name
    optional    string    query    资源名称，支持模糊查询。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段。
  --start
    optional    string    query    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowVDCMeterSummaryDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowVDCMeterSummaryDetail --skeleton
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
    "resource_name": "value",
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
hcloud ManageOneSCHCS ShowVDCMeterSummaryDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": null,
  "listStatistics": [
    {
      "atomCharge": null,
      "azCode": "no_az",
      "azName": "no_az",
      "createTime": null,
      "deleteTime": null,
      "domainId": null,
      "endTime": "2018-03-20 16:00:00",
      "flavorCharge": null,
      "flavorStatistics": [],
      "id": "9c740ac5-ded2-447d-82f1-7d746d239940::cyjIelb0314-1-test-------",
      "regionCode": "cn-global-1",
      "regionName": "TEST region",
      "resourceId": "9c740ac5-ded2-447d-82f1-7d746d239940",
      "resourceName": "cyjIelb0314-1-test-------",
      "resourceType": "hws.resource.type.lbaas",
      "resourceTypeName": "ELB",
      "startTime": "2017-03-19 16:00:00",
      "state": null,
      "statistics": [
        {
          "charge": "0.000000",
          "meterId": "49952990-3c8b-4390-a62e-369483bf8313",
          "meterKey": "ELB",
          "meterName": "ELB-Number",
          "meterType": "interval",
          "meterUnit": "Number-Hour",
          "time": "46800",
          "value": "13.00"
        }
      ],
      "upperVdc": null
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
