# ShowSubJobHistoryListV3

查看子作业列表。
|SLA项|定义|
|-----|-----|
|请求成功率| ≥99.9%|
|可用性|Tier 1|
|数据一致性|最终一致，不一致时长<1min|
|吞吐量|60次/分钟|
|TP50请求时延|500 ms|
|TP99.9请求时延|1000 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/moautoops/v3/job-histories/{{jobHistoryId}}/job-histories`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --jobHistoryId
    required    string    path    历史作业Id。数字，最大长度19位。
  --limit
    optional    integer    query    单页数据量，最大1000，默认值为10。
  --offset
    optional    integer    query    偏移量，默认为0。
  --sortBy
    optional    string    query    排序字段，默认按照start_time排序。可取值为(name为作业历史名称):
    *  start_time 
    *  end_time
    *  cost_time 
    *  name
  --sortOrder
    optional    string    query    排序顺序，默认为降序。可取值为：
    * desc（降序）
    * asc （升序）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ShowSubJobHistoryListV3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryListV3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "jobHistoryId": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sortBy": "value",
    "sortOrder": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryListV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobHistories": [
    {
      "costTime": 5616,
      "endTime": "1584171929285",
      "executeEnvironment": "agent",
      "executeMode": "manual",
      "executingCount": 0,
      "executor": "admin",
      "failCode": null,
      "failDetail": null,
      "failedCount": 1,
      "graphContent": null,
      "id": "4011",
      "inputParams": [
        {
          "datatype": null,
          "fileName": null,
          "hide": false,
          "mandatory": false,
          "paramDesc": null,
          "paramId": "6056",
          "paramName": "user",
          "paramSeq": 0,
          "paramType": "text",
          "paramValue": "dbuser",
          "paramValueExt": [],
          "validateRule": null
        }
      ],
      "jobId": null,
      "jobName": "shell",
      "jobStatus": "failed",
      "jobType": "operation",
      "name": "shell20200314154523",
      "operationId": "FFFF116056654CFEB2496AFEC21D1B28",
      "operationName": "shell",
      "outputParams": [],
      "remark": null,
      "scriptContent": "eeee",
      "scriptLanguage": "shell",
      "startTime": "1584171923669",
      "successCount": 0,
      "taskInfos": [],
      "waitingCount": 0
    },
    {
      "costTime": 5616,
      "endTime": "1584171929285",
      "executeEnvironment": "agent",
      "executeMode": "manual",
      "executingCount": 0,
      "executor": "admin",
      "failCode": null,
      "failDetail": null,
      "failedCount": 1,
      "graphContent": null,
      "id": "4012",
      "inputParams": [
        {
          "datatype": null,
          "fileName": null,
          "hide": false,
          "mandatory": false,
          "paramDesc": null,
          "paramId": "6056",
          "paramName": "user",
          "paramSeq": 0,
          "paramType": "text",
          "paramValue": "dbuser",
          "paramValueExt": [],
          "validateRule": null
        }
      ],
      "jobId": null,
      "jobName": "shell",
      "jobStatus": "failed",
      "jobType": "operation",
      "name": "shell20200314154523",
      "operationId": "FFFF116056654CFEB2496AFEC21D1B28",
      "operationName": "shell",
      "outputParams": [],
      "remark": null,
      "scriptContent": "eeee",
      "scriptLanguage": "shell",
      "startTime": "1584171923669",
      "successCount": 0,
      "taskInfos": [],
      "waitingCount": 0
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
