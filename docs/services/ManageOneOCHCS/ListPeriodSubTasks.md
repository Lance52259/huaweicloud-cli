# ListPeriodSubTasks

查询周期任务的子任务列表

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /services/care/periodHcSubTasks/{{periodTaskId}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ListPeriodSubTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListPeriodSubTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ListPeriodSubTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
