# ShowPipleineStatus

获取流水线状态,阶段及任务信息

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v3/pipelines/{{pipeline_id}}/status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --pipeline_id
    required    string    path    要获取状态的流水线ID
  --build_id
    optional    string    query    要获取状态的执行ID
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowPipleineStatus --cli-profile=profileName --pipeline_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  build_id
    string    流水线执行ID
  detail_url
    string    流水线详情页地址
  elapsed_time
    string    执行耗时
  end_time
    string    结束执行时间
  executor
    string    执行人
  outcome
    string    流水线执行结果。取值及含义：success：成功；error：失败；aborted：终止
  parameters
    array    流水线参数
  parameters.name
    string    参数名称
  parameters.value
    string    参数值
  pipeline_id
    string    流水线ID
  pipeline_name
    string    流水线名称
  start_time
    string    开始执行时间
  states
    array    流水线执行情况
  states.children
    array    子任务运行信息(对任务来说是空的)
  states.children.children
    array    子任务运行信息(对任务来说是空的)
  states.children.detail_url
    string    任务运行记录跳转链接
  states.children.elapsed_time
    string    运行耗时
  states.children.end_time
    string    执行结束时间
  states.children.error_code
    string    错误码
  states.children.error_msg
    string    错误信息
  states.children.id
    string    阶段或任务标识
  states.children.name
    string    阶段或任务名称
  states.children.outcome
    string    运行结果。取值及含义：success：成功；error：失败；aborted：终止
  states.children.start_time
    string    执行开始时间
  states.children.status
    string    运行状态。取值和含义：waiting：等待;running：执行中;verifying：待审核；suspending：挂起;completed：完成
  states.children.type
    string    类别(阶段/任务)
  states.detail_url
    string    任务运行记录跳转链接
  states.elapsed_time
    string    运行耗时
  states.end_time
    string    执行结束时间
  states.error_code
    string    错误码
  states.error_msg
    string    错误信息
  states.id
    string    阶段或任务标识
  states.name
    string    阶段或任务名称
  states.outcome
    string    运行结果。取值及含义：success：成功；error：失败；aborted：终止
  states.start_time
    string    执行开始时间
  states.status
    string    运行状态。取值和含义：waiting：等待;running：执行中;verifying：待审核；suspending：挂起;completed：完成
  states.type
    string    类别(阶段/任务)
  status
    string    流水线运行状态。取值及含义：waiting：等待；running：执行中；verifying：待审核；suspending：挂起；completed：完成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "build_id": "22",
  "detail_url": "https://example.com/pipeline/detail/36ec78d912d6428bbe4a3a8ed357d176",
  "elapsed_time": "14",
  "end_time": "2020-06-11 11:54:23\"",
  "executor": "executor",
  "outcome": "error",
  "parameters": [
    {
      "$ref": "#/definitions/PipelineParameter/example"
    }
  ],
  "pipeline_id": "36ec78d912d6428bbe4a3a8ed357d176",
  "pipeline_name": "pipeline-202004241544382",
  "start_time": "2020-06-11 11:54:08",
  "states": [
    {
      "$ref": "#/definitions/PipelineStateStatus/example"
    }
  ],
  "status": "waiting"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
