# ListTrainingJobEvents

获取训练作业事件列表。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
  --end_time
    optional    string    query    结束时间，需要与开始时间一起传入。
  --level
    optional    string    query    指定返回的事件级别，取值范围[Info Error Warning]。
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为50。
  --offset
    optional    integer    query    **参数解释**：分页列表的起始页。
    **约束限制**：最小为0。例如设置为0，则表示从第一页开始查询。
    **取值范围**：不涉及。
    **默认取值**：默认为0。
  --order
    optional    string    query    instance order
  --pattern
    optional    string    query    指定事件信息包含的内容，最长256个字符。
  --start_time
    optional    string    query    开始时间，需要与结束时间一起传入。
```

## 请求示例

1. 执行 `hcloud ModelArts ListTrainingJobEvents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ListTrainingJobEvents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "training_job_id": "value"
  },
  "query": {
    "end_time": "value",
    "level": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "pattern": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud ModelArts ListTrainingJobEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：总条数。
    **取值范围**：不涉及。
  limit
    integer    **参数解释**：最大显示条数。
    **取值范围**：不涉及。
  offset
    integer    **参数解释**：查询作业的页数，最小为0。例如设置为0，则表示从第一页开始查询。
    **取值范围**：不涉及。
  order
    string    **参数解释**：排序方式。
    **取值范围**：不涉及。
  start_time
    string    **参数解释**：事件的开始时间。
    **取值范围**：不涉及。
  end_time
    string    **参数解释**：事件的结束时间。
    **取值范围**：不涉及。
  events.[N].message
    string    事件信息。
  events.[N].level
    string    事件级别。
  events.[N].time
    string    事件发生的时间。
  events.[N].source
    string    **参数解释**：事件来源。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": "2022-11-29T16:53:11+08:00",
  "events": [
    {
      "level": "Error",
      "message": "Training job failed.",
      "source": "Job",
      "time": "2022-11-26T16:03:41+08:00"
    },
    {
      "level": "Info",
      "message": "[Job: modelarts-job-5bd61eea-9de2-4864-a0f7-5fae966171b5] ExecuteAction: Start to execute action TerminateJob",
      "source": "K8S",
      "time": "2022-11-26T16:03:16+08:00"
    },
    {
      "level": "Info",
      "message": "[worker-0][time used：0.296s] Upload training output(parameter name: train_url) finished.",
      "source": "Task",
      "time": "2022-11-26T16:03:12+08:00"
    },
    {
      "level": "Info",
      "message": "[worker-0] Training output(parameter name: train_url) Uploading.",
      "source": "Task",
      "time": "2022-11-26T16:03:12+08:00"
    },
    {
      "level": "Info",
      "message": "[worker-0] Training finished. Exit code 1.",
      "source": "Task",
      "time": "2022-11-26T16:03:11+08:00"
    },
    {
      "level": "Info",
      "message": "[worker-0] training started.",
      "source": "Task",
      "time": "2022-11-26T16:02:10+08:00"
    },
    {
      "level": "Info",
      "message": "Training job is running.",
      "source": "Job",
      "time": "2022-11-26T16:02:09+08:00"
    },
    {
      "level": "Info",
      "message": "[Pod: modelarts-job-5bd61eea-9de2-4864-a0f7-5fae966171b5-worker-0] Started: Started container",
      "source": "K8S",
      "time": "2022-11-26T16:02:06+08:00"
    },
    {
      "level": "Info",
      "message": "[Pod: modelarts-job-5bd61eea-9de2-4864-a0f7-5fae966171b5-worker-0] SuccessfulCreate: Created container",
      "source": "K8S",
      "time": "2022-11-26T16:02:06+08:00"
    },
    {
      "level": "Info",
      "message": "[Pod: modelarts-job-5bd61eea-9de2-4864-a0f7-5fae966171b5-worker-0] Pulled: Successfully pulled image \"swr.cn-north-7.myhuaweicloud.com/modelarts-job-dev-image/modelarts-tool-container:1.0.0-5.3.1-b002.2\"",
      "source": "K8S",
      "time": "2022-11-26T16:02:05+08:00"
    }
  ],
  "limit": 10,
  "offset": 0,
  "order": "desc",
  "start_time": "2022-11-26T16:01:36+08:00",
  "total": 27
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
