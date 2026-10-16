# ShowResourceHistoryNew

查询应用的资源运行情况排行。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/resource-history-new`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --resource_type
    required    string    query    资源类型。
  --time
    required    string    query    时间，合法取值：last30m,last1h,last1d,last7d,last1M。
  --filter
    optional    string    query    筛选条件，建议取值：{name:"cpuUsage",start:0,end:20}，{name:"cpuUsage",start:20,end:80}，{name:"cpuUsage",start:80,end:100}，{name:"memoryUsage",start:0,end:20}，{name:"memoryUsage",start:20,end:80}，{name:"memoryUsage",start:80,end:100}，{name:"diskUsage",start:0,end:20}，{name:"diskUsage",start:20,end:80}，{name:"diskUsage",start:80,end:100}。
  --limit
    optional    string    query    每页显示的条目数量，1-1000，默认值为10。
  --search_name
    optional    string    query    搜索条件，合法取值：id，name。
  --search_value
    optional    string    query    搜索值。
  --sort_by
    optional    string    query    排序因子，合法取值：cpuUsage，memoryUsage，diskUsage。
  --sort_order
    optional    boolean    query    排序方式，合法取值：false，true。
  --start
    optional    string    query    分页查询的起始位置，默认值为0。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowResourceHistoryNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowResourceHistoryNew --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "filter": "value",
    "limit": "value",
    "resource_type": "value",
    "search_name": "value",
    "search_value": "value",
    "sort_by": "value",
    "sort_order": true,
    "start": "value",
    "time": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowResourceHistoryNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultCount": 1,
  "resultData": [
    {
      "cpu_average_usage": 3.6650000000000005,
      "cpu_max_usage": 3.73,
      "cpu_usage_detail": [
        {
          "timestamp": "1592356500000",
          "timestampStr": "2020-06-17 09:15:00",
          "value": null
        },
        {
          "timestamp": "1592356800000",
          "timestampStr": "2020-06-17 09:20:00",
          "value": "3.61"
        },
        {
          "timestamp": "1592357100000",
          "timestampStr": "2020-06-17 09:25:00",
          "value": "3.69"
        },
        {
          "timestamp": "1592357400000",
          "timestampStr": "2020-06-17 09:30:00",
          "value": "3.69"
        },
        {
          "timestamp": "1592357700000",
          "timestampStr": "2020-06-17 09:35:00",
          "value": "3.59"
        },
        {
          "timestamp": "1592358000000",
          "timestampStr": "2020-06-17 09:40:00",
          "value": "3.68"
        },
        {
          "timestamp": "1592358300000",
          "timestampStr": "2020-06-17 09:45:00",
          "value": "3.73"
        }
      ],
      "disk_average_usage": 40.72,
      "disk_max_usage": 40.72,
      "disk_usage_detail": [
        {
          "timestamp": "1592356500000",
          "timestampStr": "2020-06-17 09:15:00",
          "value": null
        },
        {
          "timestamp": "1592356800000",
          "timestampStr": "2020-06-17 09:20:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592357100000",
          "timestampStr": "2020-06-17 09:25:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592357400000",
          "timestampStr": "2020-06-17 09:30:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592357700000",
          "timestampStr": "2020-06-17 09:35:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592358000000",
          "timestampStr": "2020-06-17 09:40:00",
          "value": "40.72"
        },
        {
          "timestamp": "1592358300000",
          "timestampStr": "2020-06-17 09:45:00",
          "value": "40.72"
        }
      ],
      "id": "61110fdf-db92-4c04-9381-49ccedbd50d1",
      "layer": "virtual",
      "memory_average_usage": 20.763333333333332,
      "memory_max_usage": 21.1,
      "memory_usage_detail": [
        {
          "timestamp": "1592356500000",
          "timestampStr": "2020-06-17 09:15:00",
          "value": null
        },
        {
          "timestamp": "1592356800000",
          "timestampStr": "2020-06-17 09:20:00",
          "value": "20.45"
        },
        {
          "timestamp": "1592357100000",
          "timestampStr": "2020-06-17 09:25:00",
          "value": "21.10"
        },
        {
          "timestamp": "1592357400000",
          "timestampStr": "2020-06-17 09:30:00",
          "value": "20.41"
        },
        {
          "timestamp": "1592357700000",
          "timestampStr": "2020-06-17 09:35:00",
          "value": "21.09"
        },
        {
          "timestamp": "1592358000000",
          "timestampStr": "2020-06-17 09:40:00",
          "value": "20.45"
        },
        {
          "timestamp": "1592358300000",
          "timestampStr": "2020-06-17 09:45:00",
          "value": "21.08"
        }
      ],
      "name": "Compu_lyz",
      "resource_alarm": {
        "critical_latest": {
          "timestamp": null,
          "timestampStr": null,
          "value": "0"
        },
        "major_latest": {
          "timestamp": null,
          "timestampStr": null,
          "value": "0"
        },
        "minor_latest": {
          "timestamp": null,
          "timestampStr": null,
          "value": "0"
        },
        "warning_latest": {
          "timestamp": null,
          "timestampStr": null,
          "value": "0"
        }
      },
      "resource_type": "ecs"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
