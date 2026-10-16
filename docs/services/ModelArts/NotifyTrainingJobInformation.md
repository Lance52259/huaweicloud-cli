# NotifyTrainingJobInformation

训练事件上报给业务面

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks/{{task_id}}/reports/{{report_type}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --report_type
    required    string    path    **参数解释**：事件上报类型。
    **约束限制**：不涉及。
    **取值范围**：取"training-event"。
    **默认取值**：不涉及。
  --task_id
    required    string    path    **参数解释**：训练作业的任务名称。可从训练作业详情中的status.tasks字段中获取。
    **约束限制**：单节点默认为"worker-0"，多节点则为"worker-0"、"worker-1"，依次类推。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --training_job_id
    required    string    path    **参数解释**：训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --type
    optional    string    body    事件上报的类型
```

## 请求示例

1. 执行 `hcloud ModelArts NotifyTrainingJobInformation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts NotifyTrainingJobInformation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "report_type": "value",
    "task_id": "value",
    "training_job_id": "value"
  }
}
```

```bash
hcloud ModelArts NotifyTrainingJobInformation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
