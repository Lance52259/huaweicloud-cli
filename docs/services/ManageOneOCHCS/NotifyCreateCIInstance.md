# NotifyCreateCIInstance

资源实例异步更新或创建。

**接口SLA：**

|SLA项|定义|
|-----|-----|
|请求成功率| ≥ 99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|10 tps|
|TP50请求时延|500 ms|
|TP99.9请求时延|1500 ms|


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/cmdb/v1/instances/async/{{className}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --className
    required    string    path    资源类型标示
  --datas.[N].{*}
    required    object    body    数据
  --errorMessage
    optional    string    body    异常信息，上报数据ABABNORMAL需要填写异常原因。
  --reportState
    optional    string    body    本次上报数据的状态。默认为NORMAL；ABABNORMAL表示第三方接入系统生成上报数据时内部发生异常。
  --supportResClass.[N]
    optional    array<string>    body    资源对账时必填，该系统支持的所有资源类型
  --taskId
    optional    string    body    资源对账时必填，任务ID，最大长度128。此ID为对应资源的调度任务ID，通过查询TBL_SCHDLR_TASK_ITEM表获取，且任务状态必须是执行中才能上报成功。
  --timeStamp
    optional    integer    body    上报资源产生时的时间戳，调用资源异步上报接口时必填
  --totalNum
    optional    integer    body    资源对账时必填,-1 表示本批上报数据未完成
```

## 请求示例

1. 执行 `hcloud ManageOneOCHCS NotifyCreateCIInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS NotifyCreateCIInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datas": [
      {
        "{*}": "value"
      }
    ],
    "errorMessage": "value",
    "reportState": "value",
    "supportResClass": [
      {}
    ],
    "taskId": "value",
    "timeStamp": 1,
    "totalNum": 1
  },
  "path": {
    "className": "value"
  }
}
```

```bash
hcloud ManageOneOCHCS NotifyCreateCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
