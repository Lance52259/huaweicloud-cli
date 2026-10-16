# ShowResourceHistoryFilter

查询应用的资源运行情况汇总。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/resource-history-collect`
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
  --filters
    required    string    query    筛选条件，建议取值：[{start:0,end:20},{start:20,end:80},{start:80,end:100}]。
  --resource_type
    required    string    query    资源类型。
  --time
    required    string    query    时间，合法取值：last30m,last1h,last1d,last7d,last1M。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowResourceHistoryFilter --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowResourceHistoryFilter --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "filters": "value",
    "resource_type": "value",
    "time": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowResourceHistoryFilter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metric_info": [
    {
      "metric_and_count": [
        {
          "metric": "0%-20%",
          "metric_count": 2
        },
        {
          "metric": "20%-80%",
          "metric_count": 0
        },
        {
          "metric": "80%-100%",
          "metric_count": 0
        }
      ],
      "metric_name": "cpuUsage"
    },
    {
      "metric_and_count": [
        {
          "metric": "0%-20%",
          "metric_count": 1
        },
        {
          "metric": "20%-80%",
          "metric_count": 1
        },
        {
          "metric": "80%-100%",
          "metric_count": 0
        }
      ],
      "metric_name": "memoryUsage"
    },
    {
      "metric_and_count": [
        {
          "metric": "0%-20%",
          "metric_count": 0
        },
        {
          "metric": "20%-80%",
          "metric_count": 2
        },
        {
          "metric": "80%-100%",
          "metric_count": 0
        }
      ],
      "metric_name": "diskUsage"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
