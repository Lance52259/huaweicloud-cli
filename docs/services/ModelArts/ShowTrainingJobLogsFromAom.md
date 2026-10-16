# ShowTrainingJobLogsFromAom

查询训练作业指定任务的日志接口用于获取ModelArts平台上指定训练作业任务的实时运行日志。
该接口适用于以下场景：当用户需要查看特定训练任务的运行日志以便排查问题或监控训练进度时，可以通过此接口获取日志内容。使用该接口的前提条件是用户已知训练作业ID和任务ID，并具有查看日志的权限。查询操作完成后，平台将返回包含日志内容、起止行号等信息。若训练作业ID或任务ID不存在、任务未生成日志或用户无权限操作，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/logs/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    训练作业的任务名称。可从训练作业详情中的status.tasks字段中获取。
  --training_job_id
    required    string    path    训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
  --base_line
    optional    string    query    **参数解释**：日志查询的基线行号，用于分页查询。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及（从最新日志开始查询）。
  --lines
    optional    integer    query    **参数解释**：返回的日志行数。
    **约束限制**：不涉及。
    **取值范围**：1 ~ 500。
    **默认取值**：50。
  --order
    optional    string    query    **参数解释**：日志排序方式。
    **约束限制**：不涉及。
    **取值范围**：枚举值如下：
    - asc：升序（从旧到新）
    - desc：降序（从新到旧）
    **默认取值**：desc。
```

## 请求示例

1. 执行 `hcloud ModelArts ShowTrainingJobLogsFromAom --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts ShowTrainingJobLogsFromAom --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value",
    "training_job_id": "value"
  },
  "query": {
    "base_line": "value",
    "lines": 1,
    "order": "value"
  }
}
```

```bash
hcloud ModelArts ShowTrainingJobLogsFromAom --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  start_line
    string    **参数解释**：返回日志的起始行号。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  end_line
    string    **参数解释**：返回日志的结束行号。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  lines
    integer    **参数解释**：返回的日志行数。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  content
    string    **参数解释**：日志内容。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": "[ModelArts Service Log][INFO][2021/05/18 14:28:14,207]:\n  output-handler finalizing due to: [training finished]\n[ModelArts Service Log][INFO][2021/05/18 14:28:14,207]:\n  output-handler finalized",
  "end_line": "173",
  "lines": 50,
  "start_line": "123"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
