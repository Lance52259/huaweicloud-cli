# ShowJudgementDetail

根据判题任务ID获取判题结果详情

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`GET /v1/enablement/judgements/{{judgement_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --judgement_id
    required    string    path    判题任务ID
```

## 请求示例

```bash
hcloud Classroom ShowJudgementDetail --cli-profile=profileName --judgement_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_status
    string    任务回调状态:callback_success(回调成功)、callback_error(回调出错)
  status
    string    任务运行状态:success(成功)、compile_error(编译错误)、internal_error(系统内部错误)、run_timeout(运行超时)、judging(代码运行中)、runtime_error(运行出错)、output_match_error(不符合输出规范)
  judgement_id
    string    判题任务ID
  start_time
    string    任务开始时间
  end_time
    string    任务结束时间
  result.output
    string    标准类型输出结果
  result.file_id
    string    文件形式输出的文件id，可根据文件id下载详情
  result.image_id
    string    图片形式输出的图片id，可根据图片id下载详情
  result.case_count
    integer    用例形式输出的用例总个数
  result.executed_count
    integer    用例形式输出的已执行用例的个数
  result.testcases.[N].output
    string    用例实际运行结果输出
  result.testcases.[N].case_status
    string    用例运行结果状态： judgeout判题类型对应：pass（用例比对成功）、failed（用例比对失败）； caseout判题类型对应：success（用例运行成功）、error（用例运行失败）；run_timeout（用例运行超时）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": "2021-07-15 19:49:28",
  "judgement_id": "933b85316de54cea9e650d5f4f6b7ad2",
  "result": {
    "case_count": 2,
    "executed_count": 1,
    "file_id": "b47e7d4e-ae9e-43a2-a452-c2aa6bfb5ee9.txt",
    "image_id": "94737d4e-ae9e-43a2-9702-bda76bfb5ee9.png",
    "output": "java sysout",
    "testcases": [
      {
        "case_status": "pass",
        "output": "actual output"
      }
    ]
  },
  "start_time": "2021-07-15 19:49:22",
  "status": "compile_error",
  "task_status": "callback_success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CM.0003",
  "error_msg": "请求参数有误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CM.0001",
  "error_msg": "请求被拒绝访问"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CM.0000",
  "error_msg": "服务内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
