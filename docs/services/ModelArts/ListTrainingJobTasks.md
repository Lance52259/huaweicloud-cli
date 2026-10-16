# ListTrainingJobTasks

查询训练作业调度的实例IP、节点IP等信息，可通过schedule_count参数查询具体的某一次调度的实例信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --training_job_id
    required    string    path    **参数解释**：训练作业ID。获取方法请参见[查询训练作业列表](ListTrainingJobs.xml)。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --schedule_count
    optional    integer    query    归属于训练作业的第几次调度
```

## 请求示例

```bash
hcloud ModelArts ListTrainingJobTasks --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].task
    string    **参数解释**：实例名。
    **取值范围**：不涉及。
  [N].ip
    string    **参数解释**：实例IP。
    **取值范围**：不涉及。
  [N].host_ip
    string    **参数解释**：实例所在的节点IP。
    **取值范围**：不涉及。
  [N].schedule_count
    integer    **参数解释**：该实例归属于第几次调度。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "host_ip": "192.168.0.1",
    "ip": "172.0.0.1",
    "schedule_count": 1,
    "task": "worker-0"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
