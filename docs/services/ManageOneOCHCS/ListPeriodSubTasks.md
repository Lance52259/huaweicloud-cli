# ListPeriodSubTasks

查询周期任务的子任务列表

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /services/care/periodHcSubTasks/{{periodTaskId}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --periodTaskId
    required    string    path    周期任务ID
  --endTime
    optional    integer    query    任务结束时间戳
  --pageNo
    optional    integer    query    页码；默认值为1
  --pageSize
    optional    integer    query    页面大小；默认值为1000
  --startTime
    optional    integer    query    任务开始时间戳
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS ListPeriodSubTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListPeriodSubTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "periodTaskId": "value"
  },
  "query": {
    "endTime": 1,
    "pageNo": 1,
    "pageSize": 1,
    "startTime": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ListPeriodSubTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resultCode": 0,
  "resultDesc": [
    "success",
    "success"
  ],
  "tasklist": [
    {
      "creator": "bss_admin",
      "endTime": "16945095716501",
      "rowid": "67",
      "startTime": "1694509571348",
      "supportSceneId": "realTimed_check",
      "taskId": "67",
      "taskName": "periodic task 1234_20240909153002",
      "taskStatusFlag": "FINISH",
      "taskType": "*******",
      "taskTypeFlag": "3",
      "taskingId": "54",
      "taskperiod": "2024-09-09 15:30–2024-09-09 15:32"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
