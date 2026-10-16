# ShowBackgroundTaskProgress

查询后台任务中的指定实例的变更进度。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/tasks/{{task_id}}/progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --task_id
    required    string    path    **参数解释**：
    任务ID。
    **约束限制**：
    仅Kafka扩容时支持查询进度。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud Kafka ShowBackgroundTaskProgress --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  progress_percentage
    integer    **参数解释**：
    进度。
    **取值范围**：
    不涉及。
  remain_time
    integer    **参数解释**：
    剩余时间。
    **取值范围**：
    不涉及。
  step_list.[N].name
    string    **参数解释**：
    任务名称。 
    **取值范围**：
    不涉及。
  step_list.[N].statue
    string    **参数解释**：
    任务状态。
    **取值范围**：
    - COMPLETED：任务已完成。
    - IN_PROGRESS：任务正在进行。
    - FAILED：任务失败。
    - WAITING：等待开始。
  step_list.[N].start_time
    integer    **参数解释**：
    开始时间。    
    **取值范围**：
    不涉及。
  step_list.[N].end_time
    integer    **参数解释**：
    结束时间。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "progress_percentage": 100,
  "remain_time": 0,
  "step_list": [
    {
      "end_time": 1763350111208,
      "name": "pre_check",
      "start_time": 1763350067752,
      "statue": "COMPLETED"
    },
    {
      "end_time": 1763350189383,
      "name": "disk_expansion",
      "start_time": 1763350111326,
      "statue": "COMPLETED"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
