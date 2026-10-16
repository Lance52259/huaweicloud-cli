# ListPeriodTasks

查询周期任务列表

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /services/care/periodHcTasks`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud ManageOneOCHCS ListPeriodTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS ListPeriodTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneOCHCS ListPeriodTasks --cli-profile=profileName --cli-jsonInput=request.json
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
