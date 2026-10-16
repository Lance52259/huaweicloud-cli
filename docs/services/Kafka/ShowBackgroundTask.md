# ShowBackgroundTask

查询后台任务管理中的指定记录。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --task_id
    required    string    path    任务ID。
```

## 请求示例

```bash
hcloud Kafka ShowBackgroundTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_count
    string    **参数解释**：
    任务数量。
    **取值范围**：
    不涉及。
  tasks.[N].id
    string    **参数解释**：
    任务ID。
    **取值范围**：
    不涉及。
  tasks.[N].name
    string    **参数解释**：
    任务名称。
    **取值范围**：
    不涉及。
  tasks.[N].user_name
    string    **参数解释**：
    用户名。
    **取值范围**：
    不涉及。
  tasks.[N].user_id
    string    **参数解释**：
    用户ID。
    **取值范围**：
    不涉及。
  tasks.[N].params
    string    **参数解释**：
    任务参数。
    **取值范围**：
    不涉及。
  tasks.[N].status
    string    **参数解释**：
    任务状态。
    **取值范围**：
    - CREATED：后台任务状态为创建成功。
    - SUCCESS：后台任务状态为成功。
    - FAILED：后台任务状态为失败。
    - DELETED：后台任务状态为已删除。
    - EXECUTING：后台任务状态为执行中。
    - CANCELLED：定时任务状态为取消。
  tasks.[N].created_at
    string    **参数解释**：
    启动时间。
    **取值范围**：
    不涉及。
  tasks.[N].updated_at
    string    **参数解释**：
    结束时间。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_count": "1",
  "tasks": [
    {
      "created_at": "2020-06-15T08:55:53.606Z",
      "id": "8abfa7b272adc5b40172b73130065ae7",
      "name": "bindInstancePublicIp",
      "params": "{\"public_ip_id\":\"1aea7aed-e7d8-40ea-b3de-6f3ee9d5db9f\",\"public_ip_address\":\"100.93.2.18\",\"enable_public_ip\":true}",
      "status": "SUCCESS",
      "updated_at": "2020-06-15T08:55:56.600Z",
      "user_id": "3df5acbc24a54fadb62a043c9000a307",
      "user_name": "paas_dms"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
