# ListUpperVdcMeters

运营管理员查询租户的计量汇总信息（如果数据量超过100w，建议填写参数region_id）。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/metering/v3.0/meters`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --end_time
    required    string    query    结束时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --history
    required    boolean    query    是否已删除租户。true表示已删除；false表示使用中。
  --locale
    required    string    query    界面显示的语言类型。取值为：zh_CN（中文）或en_US（英文）。
  --start_time
    required    string    query    开始时间。时间为本地时间，格式：yyyy-mm-dd hh:mm:ss。
  --time_zone
    required    string    query    时区信息。
  --az_id
    optional    string    query    可用分区ID。
  --limit
    optional    string    query    限制每页显示的条目数量。默认取值100，取值范围：1-100。
  --region_id
    optional    string    query    地域ID。
  --resource_name
    optional    string    query    租户名称，支持模糊查询。
  --sort_dir
    optional    string    query    排序方向，取值范围asc，desc。
  --sort_key
    optional    string    query    排序字段。
  --start
    optional    string    query    分页查询的起始位置。默认从0开始，取值范围：0-2147483646。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListUpperVdcMeters --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListUpperVdcMeters --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "az_id": "value",
    "end_time": "value",
    "history": true,
    "limit": "value",
    "locale": "value",
    "region_id": "value",
    "resource_name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListUpperVdcMeters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currency": "ZWB",
  "listStatistics": [
    {
      "atomCharge": "0",
      "azCode": null,
      "azName": "All AZ",
      "createTime": "2018-03-18 18:52:20",
      "deleteTime": null,
      "domainId": "9df29e661a45442389fc9d531e967fac",
      "endTime": "2018-03-20 16:00:00",
      "flavorCharge": "0",
      "id": null,
      "regionCode": null,
      "regionName": "All Region",
      "resourceId": "f93e3a2d-f502-4140-a81a-d591a19523c2",
      "resourceName": "kjuser0319",
      "resourceType": "VDC",
      "resourceTypeName": null,
      "startTime": "2017-03-19 16:00:00",
      "state": "used",
      "statistics": [
        {
          "charge": "0",
          "meterId": "f3c5b14c-e461-4e5f-b8fd-15d9337a02a4",
          "meterUnit": "Number-hour",
          "meterValue": "0",
          "regionName": "TEST region",
          "resourceTypeName": "ECS",
          "specName": "cloud_disk"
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
