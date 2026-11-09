# NotifyTrainingJobInformation

训练事件上报给业务面

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks/{{task_id}}/reports/{{report_type}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts NotifyTrainingJobInformation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts NotifyTrainingJobInformation --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "type": "string"
  },
  "path": {
    "project_id": "value",
    "report_type": "value",
    "task_id": "value",
    "training_job_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts NotifyTrainingJobInformation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
