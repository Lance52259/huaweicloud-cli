# ListPeriodTasks

查询周期任务列表

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /services/care/periodHcTasks`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --pageNo
    optional    integer    query    页码；默认值为1
  --pageSize
    optional    integer    query    页面大小；默认值为20
  --sceneType
    optional    string    query    场景
  --taskName
    optional    string    query    任务名称
  --taskSource
    optional    string    query    任务来源
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS ListPeriodTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListPeriodTasks --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "pageNo": 1,
    "pageSize": 1,
    "sceneType": "value",
    "taskName": "value",
    "taskSource": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS ListPeriodTasks --cli-profile=profileName --cli-jsonInput=request.json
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
  "taskList": [
    {
      "creator": "OC_Admin",
      "emailFlag": 0,
      "isSnapshot": 0,
      "itemNoPassFraction": "0/1",
      "itempassrate": "100%",
      "nodepassrate": "100%",
      "progress": "100",
      "rowid": "112",
      "status": "checked",
      "supportSceneId": "realTimed_check",
      "taskId": "113",
      "taskName": "55555555",
      "taskStatusEn": "*******",
      "taskStatusFlag": "FINISH",
      "taskStatusZh": "*******",
      "taskTypeEn": "*******",
      "taskTypeFlag": "3",
      "taskTypeZh": "*******",
      "taskingId": "112",
      "taskperiod": "1725975904742–1725975950100"
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
