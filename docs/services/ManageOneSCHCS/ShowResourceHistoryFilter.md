# ShowResourceHistoryFilter

查询应用的资源运行情况汇总。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/resource-history-collect`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS ShowResourceHistoryFilter --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowResourceHistoryFilter --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS ShowResourceHistoryFilter --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
